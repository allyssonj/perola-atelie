import type { MetadataRoute } from "next";
import { siteConfig } from "@/config/site";

export default function sitemap(): MetadataRoute.Sitemap {
  return [
    {
      url: new URL("/", siteConfig.url).toString(),
      changeFrequency: "weekly",
      priority: 1,
    },
    {
      url: new URL("/politica-de-privacidade", siteConfig.url).toString(),
      changeFrequency: "yearly",
      priority: 0.2,
    },
  ];
}
