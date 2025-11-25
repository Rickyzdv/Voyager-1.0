// app/page.tsx
"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import Hero from "../components/Hero";
import Explore from "../components/Explore";
import TripsServer from "../components/TripsServer";
import Community from "../components/Community";
import Contact from "../components/Contact";
import { getToken } from "../lib/api";

export default function Home() {
  const router = useRouter();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const token = getToken();

    if (!token) {
      router.push("/login");
    } else {
      setReady(true);
    }
  }, [router]);

  if (!ready) {
    return (
      <main className="section">
        <div className="container">
          <p className="section-text">Checking session...</p>
        </div>
      </main>
    );
  }

  return (
    <main>
      <Hero />
      <Explore />
      <TripsServer />
      <Community />
      <Contact />
    </main>
  );
}
