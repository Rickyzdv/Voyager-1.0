// app/login/page.tsx
"use client";

import { useState } from "react";
import type { FormEvent } from "react";
import { useRouter } from "next/navigation";
import { apiFetch, saveToken, getApiBaseUrl } from "../../lib/api";

type LoginResponse = {
  token: string;
  user: {
    id: number;
    name: string;
    email: string;
  };
};

export default function LoginPage() {
  const router = useRouter();

  // ======== ESTADO LOGIN =========
  const [email, setEmail] = useState("ricky@example.com");
  const [password, setPassword] = useState("hola123");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // ======== ESTADO REGISTRO =========
  const [nameReg, setNameReg] = useState("");
  const [emailReg, setEmailReg] = useState("");
  const [passwordReg, setPasswordReg] = useState("");
  const [regLoading, setRegLoading] = useState(false);
  const [regError, setRegError] = useState<string | null>(null);

  // ================= LOGIN =================
  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const data = await apiFetch<LoginResponse>("/api/auth/login", {
        method: "POST",
        auth: false,
        body: {
          email: email.trim(),
          password,
        },
      });

      saveToken(data.token);
      if (typeof window !== "undefined") {
        localStorage.setItem("voyager_user", JSON.stringify(data.user));
      }

      router.push("/");
    } catch (err) {
      if (err instanceof Error) {
        const msg = err.message.toLowerCase();

        if (msg.includes("401") || msg.includes("unauthorized")) {
          setError("Correo o contraseña incorrectos");
        } else if (msg.includes("invalid") || msg.includes("credencial")) {
          setError("Correo o contraseña incorrectos");
        } else {
          setError(err.message);
        }
      } else {
        setError("Error al iniciar sesión");
      }
    } finally {
      setLoading(false);
    }
  }

  // ================= REGISTRO =================
  async function handleRegister(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setRegLoading(true);
    setRegError(null);

    try {
      // 1) Crear usuario en backend
      await apiFetch("/api/users", {
        method: "POST",
        auth: false,
        body: {
          name: nameReg.trim(),
          email: emailReg.trim(),
          password: passwordReg,
        },
      });

      // 2) Auto-login con las mismas credenciales
      const loginData = await apiFetch<LoginResponse>("/api/auth/login", {
        method: "POST",
        auth: false,
        body: {
          email: emailReg.trim(),
          password: passwordReg,
        },
      });

      saveToken(loginData.token);
      if (typeof window !== "undefined") {
        localStorage.setItem("voyager_user", JSON.stringify(loginData.user));
      }

      router.push("/");
    } catch (err) {
      if (err instanceof Error) {
        const msg = err.message.toLowerCase();

        if (msg.includes("ya está registrado") || msg.includes("correo")) {
          setRegError("Ese correo ya está registrado");
        } else if (msg.includes("datos incompletos") || msg.includes("inválid")) {
          setRegError("Revisa que todos los campos sean válidos");
        } else {
          setRegError(err.message);
        }
      } else {
        setRegError("Error al registrar usuario");
      }
    } finally {
      setRegLoading(false);
    }
  }

  return (
    <main className="auth-page">
      <div className="container">
        <div className="auth-card">
          {/* ========= COLUMNA IZQUIERDA: LOGIN ========= */}
          <section className="auth-main">
            <p className="subhead">Welcome back</p>
            <h1 className="auth-title">Log in to Voyager</h1>
            <p className="auth-subtitle">
              Sign in to explore the map, save trips and join the community.
            </p>

            <form className="auth-form" onSubmit={handleSubmit}>
              <div className="field">
                <label htmlFor="email">Email</label>
                <input
                  className="input"
                  id="email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                  placeholder="you@email.com"
                />
              </div>

              <div className="field">
                <label htmlFor="password">Password</label>
                <input
                  className="input"
                  id="password"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  placeholder="••••••••"
                />
              </div>

              {error && <p className="auth-error">{error}</p>}

              <button className="btn auth-btn" type="submit" disabled={loading}>
                {loading ? "Signing in..." : "Log in"}
              </button>

              <p className="auth-demo">
                Demo user: <code>ricky@example.com</code> / <code>hola123</code>
              </p>
            </form>
          </section>

          {/* ========= COLUMNA DERECHA: REGISTRO ========= */}
          <aside className="auth-aside">
            <h3>Create an account</h3>
            <p className="auth-aside-text">
              Save your favorite places, build trips with photos and keep your
              travel history in one place.
            </p>

            <ul className="auth-aside-text" style={{ paddingLeft: "1.2rem", marginTop: 4 }}>
              <li>Sync favorites across the map</li>
              <li>Attach photos and notes to each trip</li>
              <li>Access your data from any device</li>
            </ul>

            <form className="auth-form" onSubmit={handleRegister}>
              <div className="field">
                <label htmlFor="nameReg">Name</label>
                <input
                  className="input"
                  id="nameReg"
                  type="text"
                  value={nameReg}
                  onChange={(e) => setNameReg(e.target.value)}
                  required
                  placeholder="Your name"
                />
              </div>

              <div className="field">
                <label htmlFor="emailReg">Email</label>
                <input
                  className="input"
                  id="emailReg"
                  type="email"
                  value={emailReg}
                  onChange={(e) => setEmailReg(e.target.value)}
                  required
                  placeholder="new@email.com"
                />
              </div>

              <div className="field">
                <label htmlFor="passwordReg">Password</label>
                <input
                  className="input"
                  id="passwordReg"
                  type="password"
                  value={passwordReg}
                  onChange={(e) => setPasswordReg(e.target.value)}
                  required
                  placeholder="At least 6 characters"
                />
              </div>

              {regError && <p className="auth-error">{regError}</p>}

              <button
                className="btn auth-btn secondary"
                type="submit"
                disabled={regLoading}
              >
                {regLoading ? "Creating account..." : "Sign up & log in"}
              </button>
            </form>

            <p className="auth-api-url">
              API base URL: <code>{getApiBaseUrl()}</code>
            </p>
          </aside>
        </div>
      </div>
    </main>
  );
}
