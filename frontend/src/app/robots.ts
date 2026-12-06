import type { MetadataRoute } from "next";

export default function robots(): MetadataRoute.Robots {
  const baseUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://jobs.soluotech.com";
  return {
    rules: [
      {
        userAgent: "*",
        allow: ["/", "/welcome", "/login", "/register"],
        disallow: ["/api/", "/superadmin", "/settings", "/logs"],
      },
    ],
    sitemap: `${baseUrl}/sitemap.xml`,
    host: baseUrl,
  };
}
