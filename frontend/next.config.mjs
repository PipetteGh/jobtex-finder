/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  output: process.env.NEXT_STATIC_EXPORT === "1" ? "export" : "standalone",
  images: { unoptimized: true },
  async rewrites() {
    if (process.env.NEXT_STATIC_EXPORT === "1") return [];
    const apiTarget = process.env.JOBTEX_API_INTERNAL_URL || "http://127.0.0.1:9387";
    return [
      {
        source: "/api/:path*",
        destination: `${apiTarget}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
