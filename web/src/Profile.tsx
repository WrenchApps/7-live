import { useEffect, useState, type FormEvent } from "react";
import {
  Apple,
  Bell,
  Check,
  Droplets,
  Footprints,
  HeartHandshake,
  Moon,
  Scale,
  Sun,
  UserRound,
  Wind,
  Sprout,
  LockKeyhole,
} from "lucide-react";
import "./profile.css";

const pillars = [
  ["food", "Alimentação", Apple],
  ["water", "Água", Droplets],
  ["sun", "Luz solar", Sun],
  ["exercise", "Exercício físico", Footprints],
  ["air", "Ar puro", Wind],
  ["rest", "Descanso", Moon],
  ["balance", "Temperança", Scale],
  ["faith", "Confiança em Deus", HeartHandshake],
] as const;

type Data = {
  name: string;
  birthDate: string;
  church: string;
  district: string;
  goals: string[];
  reminders: boolean;
};
type Props = { onExpired: () => void };

export function Profile({ onExpired }: Props) {
  const [saved, setSaved] = useState<Data>();
  const [draft, setDraft] = useState<Data>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [success, setSuccess] = useState(false);

  async function request(edit?: Data) {
    setBusy(true);
    setError("");
    setSuccess(false);
    try {
      const response = await fetch(
        "/api/profile",
        edit
          ? {
              method: "PATCH",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({
                name: edit.name,
                birthDate:
                  edit.birthDate !== saved?.birthDate
                    ? edit.birthDate
                    : undefined,
                church: edit.church !== saved?.church ? edit.church : undefined,
                district:
                  edit.district !== saved?.district ? edit.district : undefined,
                goals: edit.goals !== saved?.goals ? edit.goals : undefined,
                reminders:
                  edit.reminders !== saved?.reminders
                    ? edit.reminders
                    : undefined,
              }),
            }
          : { cache: "no-store" },
      );
      if (response.status === 401) {
        onExpired();
        return;
      }
      if (response.status === 400) {
        setError("Confira o nome e a data de nascimento.");
        return;
      }
      if (!response.ok) throw Error();
      const data: Data = await response.json();
      setSaved(data);
      setDraft(data);
      setSuccess(!!edit);
    } catch {
      setError(
        edit
          ? "Não foi possível salvar. Revise os dados e tente novamente."
          : "Não foi possível carregar seu perfil.",
      );
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void request();
  }, []);

  if (!draft || !saved)
    return error ? (
      <div className="load-error">
        <p role="alert">{error}</p>
        <button onClick={() => request()}>Tentar novamente</button>
      </div>
    ) : (
      <p role="status">Carregando perfil…</p>
    );

  function update(change: Partial<Data>) {
    setDraft((current) => current && { ...current, ...change });
    setSuccess(false);
    setError("");
  }
  const today = new Date().toISOString().slice(0, 10);
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!draft || busy) return;
    if (!draft.name.trim()) {
      setError("Informe seu nome.");
      document.getElementById("name")?.focus();
      return;
    }
    if (draft.birthDate > today) {
      setError("A data de nascimento não pode estar no futuro.");
      return;
    }
    void request(draft);
  }
  return (
    <form className="profile" onSubmit={submit}>
      <div className="welcome">
        <div className="eyebrow">Meu espaço</div>
        <h1>{saved.name ? "Olá, " + saved.name + "!" : "Meu perfil"}</h1>
        <p>
          Personalize seu perfil e escolha o que quer cultivar no dia a dia.
        </p>
      </div>
      <fieldset disabled={busy} className="panels">
        <div className="panel">
          <h2>
            <UserRound /> Dados pessoais
          </h2>
          <p>Apenas o nome é obrigatório.</p>
          <label htmlFor="name">Nome</label>
          <input
            id="name"
            autoComplete="name"
            maxLength={120}
            required
            value={draft.name}
            placeholder="Como quer ser chamado?"
            onChange={(e) => update({ name: e.target.value })}
          />
          <label htmlFor="birthDate">Data de nascimento</label>
          <input
            id="birthDate"
            type="date"
            min="0001-01-01"
            max={today}
            aria-describedby="age"
            value={draft.birthDate}
            onChange={(e) => update({ birthDate: e.target.value })}
          />
          <small id="age">
            Usamos a data para contextualizar sua idade no perfil.
          </small>
          <div className="locality">
            <div>
              <label htmlFor="church">Igreja</label>
              <input
                id="church"
                maxLength={120}
                placeholder="Nome da igreja"
                aria-describedby="community"
                value={draft.church}
                onChange={(e) => update({ church: e.target.value })}
              />
            </div>
            <div>
              <label htmlFor="district">Distrito</label>
              <input
                id="district"
                maxLength={120}
                placeholder="Seu distrito"
                aria-describedby="community"
                value={draft.district}
                onChange={(e) => update({ district: e.target.value })}
              />
            </div>
          </div>
          <small id="community">
            Igreja e distrito são referências pessoais. Preenchê-los não cria
            vínculo com uma igreja.
          </small>
        </div>
        <div className="panel">
          <h2>
            <Sprout /> Meus objetivos
          </h2>
          <p>Escolha os pilares que mais interessam a você.</p>
          <div className="pillars" role="group" aria-label="Pilares">
            {pillars.map(([id, label, Icon]) => {
              const active = draft.goals.includes(id);
              return (
                <button
                  type="button"
                  key={id}
                  aria-pressed={active}
                  onClick={() =>
                    update({
                      goals: active
                        ? draft.goals.filter((v) => v !== id)
                        : [...draft.goals, id],
                    })
                  }
                >
                  <Icon size={18} />
                  {label}
                  {active && <Check size={15} className="ml-auto" />}
                </button>
              );
            })}
          </div>
          <div className="reminder">
            <Bell size={20} />
            <div>
              <label htmlFor="reminders">Lembretes</label>
              <small id="hint">
                Por enquanto, só guardamos sua preferência.
              </small>
            </div>
            <input
              id="reminders"
              type="checkbox"
              role="switch"
              aria-describedby="hint"
              checked={draft.reminders}
              onChange={(e) => update({ reminders: e.target.checked })}
            />
          </div>
        </div>
      </fieldset>
      <div className="savebar">
        {error ? (
          <p role="alert" className="error">
            {error}
          </p>
        ) : success ? (
          <p role="status">
            <Check size={18} /> Perfil salvo.
          </p>
        ) : (
          <p>
            <LockKeyhole size={15} /> Somente você pode ver estes dados.
          </p>
        )}
        <button type="submit" className="primary" disabled={busy}>
          {busy ? "Salvando…" : "Salvar alterações"}
        </button>
      </div>
    </form>
  );
}
