import { useEffect, useRef, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowRight,
  Eye,
  EyeOff,
  Leaf,
  LockKeyhole,
  Mail,
  LogOut,
  ShieldCheck,
} from "lucide-react";
import "@fontsource-variable/dm-sans";
import "@fontsource/lora/500.css";
import "./style.css";
import { Profile } from "./Profile";
import { Today } from "./Today";
import { History } from "./History";
import { validate } from "./validation";

type Mode = "login" | "register";
type Session = { email: string; expiresAt: string };
const unavailable = "Não foi possível conectar. Tente novamente.";

function Brand() {
  return (
    <div className="flex items-center gap-2 text-3xl font-bold tracking-tight">
      <span className="brand">
        <Leaf size={24} />
      </span>
      7 Lives
    </div>
  );
}

function Field({
  name,
  label,
  hint,
  error,
  autoComplete,
}: {
  name: string;
  label: string;
  hint?: string;
  error?: string;
  autoComplete: string;
}) {
  const [visible, show] = useState(false);
  const secret = name !== "email";
  return (
    <div>
      <label htmlFor={name}>{label}</label>
      <div className="field">
        {secret ? <LockKeyhole size={18} /> : <Mail size={18} />}
        <input
          id={name}
          name={name}
          autoComplete={autoComplete}
          required
          type={secret ? (visible ? "text" : "password") : "email"}
          placeholder={secret ? "Digite sua senha" : "seu@email.com"}
          aria-invalid={!!error}
          aria-describedby={name + "-hint"}
        />
        {secret && (
          <button
            type="button"
            aria-label={
              (visible ? "Ocultar " : "Mostrar ") + label.toLowerCase()
            }
            onClick={() => show(!visible)}
          >
            {visible ? <EyeOff size={19} /> : <Eye size={19} />}
          </button>
        )}
      </div>
      <small id={name + "-hint"} className={error ? "error" : ""}>
        {error || hint}
      </small>
    </div>
  );
}

function App() {
  const [route, setRoute] = useState(location.hash);
  useEffect(() => {
    const navigate = () => setRoute(location.hash);
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);
  const [mode, setMode] = useState<Mode>("login");
  const [session, setSession] = useState<Session>();
  const [busy, setBusy] = useState(true);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [notice, setNotice] = useState("");
  const generation = useRef(0);
  const signup = mode === "register";

  async function refresh() {
    const ticket = ++generation.current;
    try {
      const response = await fetch("/api/session", { cache: "no-store" });
      if (!response.ok && response.status !== 401) throw Error();
      const current: Session | undefined = response.ok
        ? await response.json()
        : undefined;
      if (ticket === generation.current) {
        setSession(current);
        if (current)
          document.getElementById("private")?.removeAttribute("hidden");
      }
    } catch {
      if (ticket === generation.current) {
        setSession(undefined);
        setErrors({ form: unavailable });
      }
    } finally {
      if (ticket === generation.current) setBusy(false);
    }
  }

  useEffect(() => {
    const conceal = () => {
      generation.current++;
      document.getElementById("private")?.setAttribute("hidden", "");
    };
    const resume = () => {
      if (document.hidden) conceal();
      else void refresh();
    };
    const restore = (ev: PageTransitionEvent) => {
      if (ev.persisted) resume();
    };
    void refresh();
    window.addEventListener("pagehide", conceal);
    window.addEventListener("pageshow", restore);
    document.addEventListener("visibilitychange", resume);
    return () => {
      window.removeEventListener("pagehide", conceal);
      window.removeEventListener("pageshow", restore);
      document.removeEventListener("visibilitychange", resume);
    };
  }, []);

  useEffect(() => {
    if (!session) return;
    const timer = window.setTimeout(
      () => {
        setSession(undefined);
        setNotice("Sua sessão expirou. Entre novamente.");
      },
      Date.parse(session.expiresAt) - Date.now(),
    );
    return () => clearTimeout(timer);
  }, [session]);

  function switchMode(next: Mode) {
    setMode(next);
    setErrors({});
    setNotice("");
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = Object.fromEntries(
      new FormData(event.currentTarget),
    ) as Record<string, string>;
    const issues = validate(data.email, data.password, data.confirmation);
    setErrors(issues);
    setNotice("");
    const field = Object.keys(issues)[0];
    if (field) {
      document.getElementById(field)?.focus();
      return;
    }
    setBusy(true);
    try {
      const response = await fetch("/api/" + mode, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
      if (response.status === 401)
        return setErrors({ form: "E-mail ou senha inválidos." });
      if (!response.ok) throw Error();
      if (signup) {
        switchMode("login");
        setNotice("Cadastro processado. Entre com seu e-mail e senha.");
      } else await refresh();
    } catch {
      setErrors({ form: unavailable });
    } finally {
      setBusy(false);
    }
  }

  async function logout() {
    generation.current++;
    setBusy(true);
    try {
      const response = await fetch("/api/logout", { method: "POST" });
      if (!response.ok && response.status !== 401) throw Error();
      setSession(undefined);
      switchMode("login");
      setNotice("Você saiu da sua conta.");
    } catch {
      setErrors({ form: "Não foi possível sair. Tente novamente." });
    } finally {
      setBusy(false);
    }
  }

  const Screen =
    route === "#perfil" ? Profile : route === "#historico" ? History : Today;
  if (session)
    return (
      <div id="private">
        <header className="account-bar">
          <Brand />
          <nav aria-label="Meu espaço">
            <a
              href="#hoje"
              aria-current={Screen === Today ? "page" : undefined}
            >
              Hoje
            </a>
            <a
              href="#historico"
              aria-current={Screen === History ? "page" : undefined}
            >
              Histórico
            </a>
            <a
              href="#perfil"
              aria-current={Screen === Profile ? "page" : undefined}
            >
              Perfil
            </a>
          </nav>
          <span>{session.email}</span>
          <button disabled={busy} onClick={logout}>
            Sair <LogOut size={17} />
          </button>
        </header>
        {errors.form && (
          <p role="alert" className="error">
            {errors.form}
          </p>
        )}
        <Screen
          key={session.email}
          onExpired={() => {
            setSession(undefined);
            setNotice("Sua sessão expirou. Entre novamente.");
          }}
        />
      </div>
    );

  return (
    <main>
      <aside>
        <Brand />
        <div className="message">
          <p>
            Pequenos hábitos.
            <br />
            Uma vida em equilíbrio.
          </p>
        </div>
      </aside>
      <article>
        <section>
          <h1>{signup ? "Crie sua conta" : "Boas-vindas!"}</h1>
          <p className="subtitle">
            {signup
              ? "Comece a acompanhar seus hábitos."
              : "Entre para acessar seu espaço pessoal."}
          </p>
          {notice && <p role="status">{notice}</p>}
          <form key={mode} noValidate onSubmit={submit} className="grid gap-5">
            <Field
              name="email"
              label="E-mail"
              autoComplete="email"
              error={errors.email}
            />
            <Field
              name="password"
              label="Senha"
              autoComplete={signup ? "new-password" : "current-password"}
              hint={signup ? "Use de 15 a 128 caracteres." : undefined}
              error={errors.password}
            />
            {signup && (
              <Field
                name="confirmation"
                label="Confirmar senha"
                autoComplete="new-password"
                error={errors.confirmation}
              />
            )}
            {errors.form && (
              <p role="alert" className="error">
                {errors.form}
              </p>
            )}
            <button className="primary" disabled={busy}>
              {busy ? "Aguarde…" : signup ? "Criar conta" : "Entrar"}{" "}
              <ArrowRight size={19} />
            </button>
          </form>
          <p className="switch">
            {signup ? "Já tem uma conta?" : "Ainda não tem uma conta?"}{" "}
            <button
              disabled={busy}
              onClick={() => switchMode(signup ? "login" : "register")}
            >
              {signup ? "Entrar" : "Criar conta"}
            </button>
          </p>
        </section>
        <footer>
          <ShieldCheck size={17} /> Acesso privado · 7 Lives
        </footer>
      </article>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
