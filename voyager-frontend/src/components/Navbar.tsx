"use client";

import { usePathname } from "next/navigation";
import type { JSX } from "react";

type NavLink = {
  href: string;
  label: string;
};

const CENTER_LINKS: ReadonlyArray<NavLink> = [
  { href: "#explore", label: "Explore" },
  { href: "#trips", label: "Trips" },
  { href: "#community", label: "Community" },
  { href: "#contact", label: "Contact" },
] as const;

const LOGOUT_LINK: NavLink = { href: "/logout", label: "Log out" };

function Navbar(): JSX.Element | null {
  const pathname = usePathname();

  // 👇 No mostramos la navbar en /login
  if (pathname === "/login") {
    return null;
  }

  return (
    <header className="nav">
      <div className="container">
        {/* Izquierda: marca / Home */}
        <a href="#home" className="brand">
          Home
        </a>

        {/* Centro: links principales */}
        <nav className="nav-links">
          {CENTER_LINKS.map((link) => (
            <a key={link.href} href={link.href}>
              {link.label}
            </a>
          ))}
        </nav>

        {/* Derecha: acción de logout */}
        <div className="nav-actions">
          <a href={LOGOUT_LINK.href} className="logout-link">
            {LOGOUT_LINK.label}
          </a>
        </div>
      </div>
    </header>
  );
}

export default Navbar;
