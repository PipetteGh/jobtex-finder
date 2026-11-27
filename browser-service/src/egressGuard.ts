import dns from "node:dns/promises";
import net from "node:net";

const defaultAllowedPrivate = (process.env.BROWSER_ALLOW_PRIVATE_HOSTS || "127.0.0.1:9388,localhost:9388,browser-service:9388")
  .split(",")
  .map((s) => s.trim().toLowerCase())
  .filter(Boolean);

const allowSet = new Set(defaultAllowedPrivate);
const dnsCache = new Map<string, { ok: boolean; reason?: string; expiresAt: number }>();
const dnsInFlight = new Map<string, Promise<void>>();
const DNS_CACHE_TTL_MS = 5 * 60 * 1000;

export function isBlockedIP(ip: string, allowPrivate: boolean): string | null {
  if (net.isIPv4(ip)) {
    const parts = ip.split(".").map(Number);
    const [a, b] = parts;
    // Link-local / Cloud Metadata (169.254.0.0/16) — ALWAYS blocked
    if (a === 169 && b === 254) return "cloud metadata / link-local IP blocked";
    if (a === 0 || a >= 224) return "reserved / multicast IP blocked";
    // Loopback
    if (a === 127) return allowPrivate ? null : "loopback address blocked unless explicitly allowlisted";
    // RFC1918 Private
    if (a === 10 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168)) {
      return allowPrivate ? null : "private network IP blocked unless explicitly allowlisted";
    }
    // CGNAT 100.64.0.0/10
    if (a === 100 && b >= 64 && b <= 127) {
      return allowPrivate ? null : "CGNAT IP blocked";
    }
    return null;
  }
  if (net.isIPv6(ip)) {
    const low = ip.toLowerCase();
    if (low === "::1") return allowPrivate ? null : "IPv6 loopback blocked";
    if (low.startsWith("fe80:") || low.startsWith("ff")) return "IPv6 link-local/multicast blocked";
    if (low.startsWith("fc") || low.startsWith("fd")) return allowPrivate ? null : "IPv6 ULA private blocked";
    return null;
  }
  return "invalid IP address";
}

export async function validateBrowserURL(rawURL: string): Promise<URL> {
  let parsed: URL;
  try {
    parsed = new URL(rawURL.trim());
  } catch {
    throw new Error(`Invalid URL: ${rawURL}`);
  }
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error(`Blocked URL scheme ${parsed.protocol}: only http/https allowed`);
  }
  const host = parsed.hostname.toLowerCase();
  const port = parsed.port || (parsed.protocol === "https:" ? "443" : "80");
  const hostPort = `${host}:${port}`;
  const privateAllowed = allowSet.has(hostPort) || allowSet.has(host);

  if (net.isIP(host)) {
    const reason = isBlockedIP(host, privateAllowed);
    if (reason) throw new Error(`SSRF Egress Guard blocked ${hostPort}: ${reason}`);
    return parsed;
  }

  const cacheKey = `${host}:${privateAllowed ? "1" : "0"}`;
  const cached = dnsCache.get(cacheKey);
  if (cached && cached.expiresAt > Date.now()) {
    if (!cached.ok) throw new Error(cached.reason || `SSRF Egress Guard blocked ${host}`);
    return parsed;
  }

  let pending = dnsInFlight.get(cacheKey);
  if (!pending) {
    pending = (async () => {
      let addrs: Array<{ address: string }> = [];
      let lastErr: unknown;
      for (let attempt = 0; attempt < 2; attempt++) {
        try {
          addrs = await dns.lookup(host, { all: true });
          if (addrs.length > 0) break;
        } catch (e) {
          lastErr = e;
          await new Promise((r) => setTimeout(r, 120));
        }
      }
      if (!addrs.length) {
        throw lastErr instanceof Error ? lastErr : new Error(`Host ${host} failed DNS lookup`);
      }
      for (const addr of addrs) {
        const reason = isBlockedIP(addr.address, privateAllowed);
        if (reason) {
          const msg = `SSRF Egress Guard blocked ${host} (${addr.address}): ${reason}`;
          dnsCache.set(cacheKey, { ok: false, reason: msg, expiresAt: Date.now() + 60_000 });
          throw new Error(msg);
        }
      }
      dnsCache.set(cacheKey, { ok: true, expiresAt: Date.now() + DNS_CACHE_TTL_MS });
    })();
    dnsInFlight.set(cacheKey, pending);
    pending.finally(() => dnsInFlight.delete(cacheKey)).catch(() => { });
  }
  await pending;
  return parsed;
}
