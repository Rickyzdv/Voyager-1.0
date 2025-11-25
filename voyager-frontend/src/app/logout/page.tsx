"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

export default function LogoutPage() {
  const router = useRouter();

  useEffect(() => {
    if (typeof window !== "undefined") {
      localStorage.removeItem("voyager_token");
      localStorage.removeItem("voyager_user");
    }
    // En cuanto limpia, redirige al login
    router.replace("/login");
  }, [router]);

  return (
    <main className="section">
      <div className="container">
        <p>Cerrando sesión...</p>
      </div>
    </main>
  );
}
