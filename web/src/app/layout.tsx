import type { Metadata, Viewport } from "next";
import {
  Cormorant_Garamond,
  Be_Vietnam_Pro,
  IBM_Plex_Mono,
} from "next/font/google";
import { ClerkProvider } from "@clerk/nextjs";
import { AuthControls } from "@/components/AuthControls";
import { isClerkConfigured } from "@/lib/clerk-config";
import { Providers } from "./providers";
import "./globals.css";

const cormorant = Cormorant_Garamond({
  subsets: ["latin", "vietnamese"],
  weight: ["500", "600"],
  style: ["normal", "italic"],
  variable: "--font-cormorant",
  display: "swap",
});

const beVietnam = Be_Vietnam_Pro({
  subsets: ["latin", "vietnamese"],
  weight: ["300", "400", "500", "600"],
  variable: "--font-be-vietnam",
  display: "swap",
});

const ibmMono = IBM_Plex_Mono({
  subsets: ["latin", "vietnamese"],
  weight: ["400", "500"],
  variable: "--font-ibm-mono",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Lá Số Tử Vi",
  description: "Tử Vi astrology engine",
};

export const viewport: Viewport = {
  themeColor: "#07070d",
  viewportFit: "cover",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const content = (
    <Providers>
      <AuthControls enabled={isClerkConfigured} />
      {children}
    </Providers>
  );

  return (
    <html
      lang="vi"
      className={`h-full ${cormorant.variable} ${beVietnam.variable} ${ibmMono.variable}`}
    >
      <body className="h-full antialiased">
        {isClerkConfigured ? <ClerkProvider>{content}</ClerkProvider> : content}
      </body>
    </html>
  );
}
