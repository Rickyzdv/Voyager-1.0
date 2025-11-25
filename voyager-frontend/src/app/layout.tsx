import "./globals.css";
import Navbar from "../components/Navbar";
import Foooter from "../components/Foooter"; // 
import type { ReactNode } from "react";

export const metadata = {
  title: "Voyager",
  description: "Discover, plan and share your trips.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Navbar />
        {children}
        <Foooter />
      </body>
    </html>
  );
}
