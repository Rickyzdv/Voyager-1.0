"use client";

import type { JSX, FormEvent } from "react";
import { useState } from "react";
import { apiFetch } from "../lib/api";

type SocialLink = {
  label: "Instagram" | "X / Twitter" | "YouTube";
  href: string;
  ariaLabel: string;
};

type ContactInfoBlock =
  | { kind: "touch"; title: string; email: string; note: string }
  | { kind: "follow"; title: string; socials: ReadonlyArray<SocialLink> }
  | { kind: "faq"; title: string; note: string; ctaLabel: string; ctaHref: string }
  | { kind: "privacy"; noteHtml: string };

const SOCIALS: ReadonlyArray<SocialLink> = [
  { label: "Instagram", href: "#", ariaLabel: "Instagram" },
  { label: "X / Twitter", href: "#", ariaLabel: "X / Twitter" },
  { label: "YouTube", href: "#", ariaLabel: "YouTube" },
] as const;

const INFO_SIDEBAR: ReadonlyArray<ContactInfoBlock> = [
  { kind: "touch", title: "Get in touch", email: "hello@voyager.app", note: "We read every message." },
  { kind: "follow", title: "Follow", socials: SOCIALS },
  {
    kind: "faq",
    title: "FAQ",
    note: "Before writing, check our common questions.",
    ctaLabel: "Open FAQ",
    ctaHref: "#",
  },
  {
    kind: "privacy",
    noteHtml:
      'We never share your data with third parties. Learn more in our <a href="#">privacy policy</a>.',
  },
] as const;

type FormIds = "name" | "email" | "subject" | "message";

type FormFieldMeta = {
  id: FormIds;
  label: string;
  type?: "text" | "email" | "textarea";
  placeholder?: string;
  required?: boolean;
  rows?: number;
};

const FORM_ROW_1: ReadonlyArray<FormFieldMeta> = [
  { id: "name", label: "Name", type: "text", placeholder: "Your name", required: true },
  { id: "email", label: "Email", type: "email", placeholder: "you@email.com", required: true },
] as const;

const FORM_ROW_2: ReadonlyArray<FormFieldMeta> = [
  { id: "subject", label: "Subject", type: "text", placeholder: "How can we help?" },
] as const;

const FORM_MESSAGE: FormFieldMeta = {
  id: "message",
  label: "Message",
  type: "textarea",
  placeholder: "Write your message...",
  required: true,
  rows: 5,
};

function Contact(): JSX.Element {
  // estado del formulario
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [subject, setSubject] = useState("");
  const [message, setMessage] = useState("");
  const [acceptPolicy, setAcceptPolicy] = useState(false);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setSuccess(null);

    if (!acceptPolicy) {
      setError("You must agree to the privacy policy.");
      return;
    }

    setLoading(true);

    try {
      await apiFetch("/api/contact-messages", {
        method: "POST",
        auth: false, // no requiere token
        body: JSON.stringify({
          name,
          email,
          subject,
          message,
          accept_policy: acceptPolicy,
        }),
      });

      setSuccess("Thanks for your message! We'll get back to you soon.");
      setName("");
      setEmail("");
      setSubject("");
      setMessage("");
      setAcceptPolicy(false);
    } catch (err) {
      if (err instanceof Error) {
        setError(err.message);
      } else {
        setError("Something went wrong. Please try again.");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <section id="contact" className="section alt">
      <div className="container">
        <h2>Contact</h2>
        <p className="section-text">
          Questions, feedback or collaboration ideas? Write to us.
        </p>

        <div className="contact-card">
          <form className="contact-form" onSubmit={handleSubmit}>
            <div className="form-row">
              {FORM_ROW_1.map((f) => (
                <div className="field" key={f.id}>
                  <label htmlFor={f.id}>{f.label}</label>
                  <input
                    className="input"
                    id={f.id}
                    name={f.id}
                    type={f.type ?? "text"}
                    placeholder={f.placeholder}
                    required={!!f.required}
                    value={f.id === "name" ? name : email}
                    onChange={(e) =>
                      f.id === "name"
                        ? setName(e.target.value)
                        : setEmail(e.target.value)
                    }
                  />
                </div>
              ))}
            </div>

            {FORM_ROW_2.map((f) => (
              <div className="field" key={f.id}>
                <label htmlFor={f.id}>{f.label}</label>
                <input
                  className="input"
                  id={f.id}
                  name={f.id}
                  type={f.type ?? "text"}
                  placeholder={f.placeholder}
                  value={subject}
                  onChange={(e) => setSubject(e.target.value)}
                />
              </div>
            ))}

            <div className="field">
              <label htmlFor={FORM_MESSAGE.id}>{FORM_MESSAGE.label}</label>
              <textarea
                className="textarea"
                id={FORM_MESSAGE.id}
                name={FORM_MESSAGE.id}
                rows={FORM_MESSAGE.rows ?? 4}
                placeholder={FORM_MESSAGE.placeholder}
                required={!!FORM_MESSAGE.required}
                value={message}
                onChange={(e) => setMessage(e.target.value)}
              />
              <small className="hint">
                Be as specific as possible (links, dates, destinations, etc.).
              </small>
            </div>

            <div className="form-row">
              <label className="check">
                <input
                  type="checkbox"
                  checked={acceptPolicy}
                  onChange={(e) => setAcceptPolicy(e.target.checked)}
                  required
                />
                <span>I agree to the privacy policy</span>
              </label>
              <span className="meta">
                Avg. reply time: <strong>24–48h</strong>
              </span>
            </div>

            {error && (
              <p style={{ color: "crimson", margin: 0, fontSize: 14 }}>{error}</p>
            )}
            {success && (
              <p style={{ color: "green", margin: 0, fontSize: 14 }}>{success}</p>
            )}

            <button className="btn" type="submit" disabled={loading}>
              {loading ? "Sending..." : "Send message"}
            </button>
          </form>

          <aside className="contact-info">
            {INFO_SIDEBAR.map((b, idx) => {
              if (b.kind === "touch") {
                return (
                  <div className="ci-block" key={`ci-${idx}`}>
                    <h4>{b.title}</h4>
                    <a className="ci-link" href={`mailto:${b.email}`}>
                      {b.email}
                    </a>
                    <p className="ci-note">{b.note}</p>
                  </div>
                );
              }
              if (b.kind === "follow") {
                return (
                  <div className="ci-block" key={`ci-${idx}`}>
                    <h4>{b.title}</h4>
                    <ul className="socials">
                      {b.socials.map((s) => (
                        <li key={s.label}>
                          <a href={s.href} aria-label={s.ariaLabel}>
                            {s.label}
                          </a>
                        </li>
                      ))}
                    </ul>
                  </div>
                );
              }
              if (b.kind === "faq") {
                return (
                  <div className="ci-block" key={`ci-${idx}`}>
                    <h4>{b.title}</h4>
                    <p className="ci-note">{b.note}</p>
                    <a className="btn small outline" href={b.ctaHref}>
                      {b.ctaLabel}
                    </a>
                  </div>
                );
              }
              return (
                <div className="ci-block muted" key={`ci-${idx}`}>
                  <p
                    className="ci-privacy"
                    dangerouslySetInnerHTML={{ __html: b.noteHtml }}
                  />
                </div>
              );
            })}
          </aside>
        </div>
      </div>
    </section>
  );
}

export default Contact;
