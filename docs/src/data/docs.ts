export const siteConfig = {
  name: "Boat Remote MCP",
  strapline: "Control existing Boat machines from your assistant",
  description:
    "A self-hosted Go MCP server for inspecting, stopping and resuming Boat machines with Keymaster OAuth.",
  repoUrl: "https://github.com/amxv/boat-remote-mcp",
  faviconHref: "/favicon.svg",
  accentColor: "#036985",
  accentColorDark: "#72cce9",
  footerSections: [
    {
      title: "Boat Remote MCP",
      text: "A narrowly scoped MCP integration for existing Boat cloud machines."
    },
    {
      title: "Authentication",
      text: "Run your own Keymaster issuer and use a scoped Boat API key."
    },
    {
      title: "Repository",
      linkPrefix: "Source: ",
      linkHref: "https://github.com/amxv/boat-remote-mcp",
      linkLabel: "github.com/amxv/boat-remote-mcp"
    }
  ]
} as const;

export const docCategories = ["Start", "Design", "Operations"] as const;

export const primaryNav = [
  { href: "/docs", label: "Docs" },
  { href: siteConfig.repoUrl, label: "GitHub", external: true }
];
