// src/lib/api.ts

const TOKEN_KEY = "voyager_token";

export function getApiBaseUrl(): string {
  return process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080";
}

export function saveToken(token: string) {
  if (typeof window === "undefined") return;
  localStorage.setItem(TOKEN_KEY, token);
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(TOKEN_KEY);
}

/**
 * Extendemos RequestInit pero redefinimos body y headers
 * para permitir objetos en body y evitar errores de TS.
 */
export type ApiRequestOptions = Omit<RequestInit, "body" | "headers"> & {
  auth?: boolean;
  headers?: Record<string, string>;
  body?: any; // 👈 Ahora acepta objetos sin marcar error
};

export async function apiFetch<T = any>(
  path: string,
  options: ApiRequestOptions = {}
): Promise<T> {
  const { auth = true, headers, body, ...rest } = options;

  // Headers como objeto plano
  const finalHeaders: Record<string, string> = {
    ...(headers || {}),
  };

  // Si la ruta es protegida -> agregar token
  if (auth) {
    const token = getToken();
    if (token) {
      finalHeaders["Authorization"] = `Bearer ${token}`;
    }
  }

  let finalBody = body;

  // Si es FormData -> dejar que fetch lo maneje
  if (body instanceof FormData) {
    // Nada
  } else {
    // JSON normal
    finalHeaders["Content-Type"] =
      finalHeaders["Content-Type"] ?? "application/json";

    if (body && typeof body !== "string") {
      finalBody = JSON.stringify(body);
    }
  }

  const res = await fetch(`${getApiBaseUrl()}${path}`, {
    ...rest,
    headers: finalHeaders,
    body: finalBody,
  });

  const method = (rest.method || "GET").toString().toUpperCase();

  // Manejo de errores
  if (!res.ok) {
    // DELETE /favorites/{id} con 404 lo tratamos como OK
    if (
      method === "DELETE" &&
      res.status === 404 &&
      path.startsWith("/api/favorites/")
    ) {
      return undefined as T;
    }

    let message = `API error (${res.status})`;

    try {
      const text = await res.text();
      if (text) {
        try {
          const data = JSON.parse(text);

          if (typeof data?.error === "string") {
            message = data.error;
          } else if (typeof data?.message === "string") {
            message = data.message;
          }
        } catch {
          message = text;
        }
      }
    } catch {}

    throw new Error(message);
  }

  // Respuestas sin cuerpo
  if (res.status === 204) return undefined as T;

  const text = await res.text();
  if (!text) return undefined as T;

  return JSON.parse(text) as T;
}
