import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  Archive,
  Check,
  Pencil,
  Plus,
  Sprout,
  X,
  CalendarDays,
  Flame,
  Circle,
  Settings2,
} from "lucide-react";
import { pillars } from "./pillars";
import "./today.css";

const units = {
  cups: "copos",
  minutes: "minutos",
  portions: "porções",
  check: "sim ou não",
};
type Habit = {
  id: number;
  name: string;
  pillar: string;
  unit: keyof typeof units;
  target: number;
  total: number;
  done: boolean;
  nextTarget?: number;
  archiveTomorrow: boolean;
};
type Day = {
  streak: number;
  date: string;
  habits: Habit[];
  completed: number;
  percent: number | null;
};
type Editor =
  | { action: "create" }
  | { action: "record" | "target" | "archive"; habit: Habit };
type Operation = Editor["action"] | "today";

export function Today({ onExpired }: { onExpired: () => void }) {
  const [day, setDay] = useState<Day>();
  const [editor, setEditor] = useState<Editor>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);

  async function send(action: Operation, fields: Record<string, unknown> = {}) {
    setBusy(true);
    setError("");
    try {
      const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
      const response = await fetch("/api/habits/" + action, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          zone,
          date: action === "today" ? undefined : day?.date,
          ...fields,
        }),
      });
      if (response.status === 401) {
        onExpired();
        return;
      }
      if (response.status === 409 || response.status === 404) {
        setStale(true);
        setError("A rotina mudou ou o dia virou. Atualize antes de continuar.");
        return;
      }
      if (response.status === 400) {
        setError("Confira o nome, o pilar e os valores informados.");
        return;
      }
      if (!response.ok) throw Error();
      const updated: Day = await response.json();
      setDay(updated);
      setStale(false);
      setEditor(undefined);
    } catch {
      setError(
        action === "today"
          ? "Não foi possível carregar a rotina."
          : "Não foi possível confirmar a alteração. Confira a rotina antes de tentar de novo.",
      );
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void send("today");
  }, []);

  const warning = error && (
    <div role="alert" className="day-error">
      {error}{" "}
      <button type="button" disabled={busy} onClick={() => send("today")}>
        Atualizar
      </button>
    </div>
  );
  if (!day) return warning || <p role="status">Carregando hábitos…</p>;
  const blocked = busy || stale;
  const date = new Date(day.date + "T12:00:00").toLocaleDateString("pt-BR", {
    weekday: "long",
    day: "numeric",
    month: "long",
  });
  function open(next: Editor) {
    setError("");
    setEditor(next);
  }
  return (
    <div className="today">
      <div className="welcome day-hero">
        <div>
          <div className="eyebrow flex items-center gap-2">
            <CalendarDays size={16} />
            {date}
          </div>
          <h1>Hoje</h1>
          <a
            href="#historico"
            className="inline-flex items-center gap-1 font-semibold text-sm text-emerald-900"
          >
            <Flame size={16} />{" "}
            {day.streak === 1 ? "1 dia seguido" : day.streak + " dias seguidos"}
          </a>
          <p aria-live="polite">
            {day.habits.length
              ? day.completed + " de " + day.habits.length + " metas cumpridas"
              : "Seu dia começa com um pequeno passo."}
          </p>
        </div>
        {day.percent !== null && (
          <div className="ring" aria-label="Progresso diário">
            <svg viewBox="0 0 100 100" aria-hidden="true">
              <circle
                cx="50"
                cy="50"
                r="43"
                pathLength="100"
                stroke="#d2e7db"
              />
              <circle
                cx="50"
                cy="50"
                r="43"
                pathLength="100"
                stroke="#176454"
                strokeDasharray={day.percent + " 100"}
              />
            </svg>
            <strong>{day.percent}%</strong>
          </div>
        )}
      </div>
      {!editor && warning}
      {day.habits.length === 0 ? (
        <div className="first-habit">
          <Sprout size={38} />
          <h2>Qual hábito você quer cultivar?</h2>
          <p>Escolha uma ação para marcar ou uma quantidade para acompanhar.</p>
          <button
            disabled={blocked}
            className="primary"
            onClick={() => open({ action: "create" })}
          >
            <Plus size={19} />
            Criar primeiro hábito
          </button>
        </div>
      ) : (
        <>
          <div className="day-toolbar">
            <h2>Meus hábitos</h2>
            <button
              disabled={blocked}
              className="primary"
              onClick={() => open({ action: "create" })}
            >
              <Plus size={18} />
              Novo hábito
            </button>
          </div>
          <ul className="habit-list">
            {day.habits.map((h) => {
              const [, label, Icon] = pillars.find(
                ([key]) => key === h.pillar,
              )!;
              const simple = h.unit === "check";
              return (
                <li key={h.id} className={h.done ? "done" : ""}>
                  <span className={"habit-icon " + h.pillar}>
                    <Icon size={24} />
                  </span>
                  <div className="habit-title">
                    <small>{label}</small>
                    <h3>{h.name}</h3>
                    {h.archiveTomorrow ? (
                      <small>Arquivado a partir de amanhã</small>
                    ) : h.nextTarget ? (
                      <small>
                        Amanhã: {h.nextTarget} {units[h.unit]}
                      </small>
                    ) : null}
                  </div>
                  {simple ? (
                    <button
                      className="record"
                      disabled={blocked}
                      aria-pressed={h.done}
                      aria-label={
                        (h.done ? "Desmarcar " : "Concluir ") + h.name
                      }
                      onClick={() =>
                        send("record", { id: h.id, total: h.done ? 0 : 1 })
                      }
                    >
                      {h.done ? <Check size={18} /> : <Circle size={17} />}
                      {h.done ? "Concluído" : "Concluir"}
                    </button>
                  ) : (
                    <button
                      className="record"
                      disabled={blocked}
                      aria-label={"Registrar total de " + h.name}
                      onClick={() => open({ action: "record", habit: h })}
                    >
                      {h.done && <Check size={17} />}
                      {h.total} de {h.target} {units[h.unit]}
                      <Pencil size={15} />
                    </button>
                  )}
                  <div className="habit-actions">
                    {!h.archiveTomorrow && !simple && (
                      <button
                        disabled={blocked}
                        title="Editar meta"
                        aria-label={"Editar meta de " + h.name}
                        onClick={() => open({ action: "target", habit: h })}
                      >
                        <Settings2 size={19} />
                      </button>
                    )}
                    {!h.archiveTomorrow && (
                      <button
                        disabled={blocked}
                        title="Arquivar"
                        aria-label={"Arquivar " + h.name}
                        onClick={() => open({ action: "archive", habit: h })}
                      >
                        <Archive size={18} />
                      </button>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        </>
      )}
      {editor && (
        <HabitDialog
          editor={editor}
          busy={busy}
          blocked={blocked}
          close={() => {
            setEditor(undefined);
            if (!stale) setError("");
          }}
          save={send}
        >
          {warning}
        </HabitDialog>
      )}
    </div>
  );
}

function HabitDialog({
  editor,
  busy,
  blocked,
  close,
  save,
  children,
}: {
  editor: Editor;
  busy: boolean;
  blocked: boolean;
  close: () => void;
  save: (action: Operation, data: Record<string, unknown>) => void;
  children: React.ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const [unit, setUnit] = useState("check");
  useEffect(() => {
    const dialog = ref.current!;
    dialog.showModal();
    return () => dialog.close();
  }, []);
  const { action } = editor;
  const titles = {
    create: "Novo hábito",
    record: "Registrar total",
    target: "Editar meta",
    archive: "Arquivar hábito?",
  };
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (blocked) return;
    const form = new FormData(event.currentTarget);
    if (editor.action === "create") {
      save("create", {
        name: form.get("name"),
        pillar: form.get("pillar"),
        unit,
        target: unit === "check" ? 1 : Number(form.get("amount")),
      });
    } else {
      const id = editor.habit.id;
      const value = Number(form.get("amount"));
      save(
        action,
        action === "record"
          ? { id, total: value }
          : action === "target"
            ? { id, target: value }
            : { id },
      );
    }
  }
  return (
    <dialog
      className="habit-dialog"
      ref={ref}
      aria-labelledby="habit-heading"
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) close();
      }}
    >
      <form onSubmit={submit}>
        <div className="flex items-center justify-between">
          <h2 id="habit-heading">{titles[action]}</h2>
          <button
            type="button"
            aria-label="Fechar"
            disabled={busy}
            onClick={close}
          >
            <X size={21} />
          </button>
        </div>
        {editor.action === "create" ? (
          <>
            <label>
              Nome do hábito
              <input
                required
                name="name"
                maxLength={100}
                pattern=".*\S.*"
                placeholder="Ex.: Caminhar no parque"
              />
            </label>
            <label>
              Pilar
              <select name="pillar" required defaultValue="">
                <option value="" disabled>
                  Escolha um pilar
                </option>
                {pillars.map(([key, label]) => (
                  <option key={key} value={key}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Como acompanhar
              <select value={unit} onChange={(e) => setUnit(e.target.value)}>
                <option value="check">Marcar como concluído</option>
                <option value="cups">Quantidade em copos</option>
                <option value="minutes">Duração em minutos</option>
                <option value="portions">Quantidade em porções</option>
              </select>
            </label>
            {unit !== "check" && <Amount label="Meta diária" min={1} />}
          </>
        ) : (
          <>
            <h3>{editor.habit.name}</h3>
            {editor.action === "record" ? (
              <>
                <p>
                  Informe o total de hoje. O valor anterior será substituído.
                </p>
                <Amount
                  label={"Total em " + units[editor.habit.unit]}
                  min={0}
                  value={editor.habit.total}
                />
              </>
            ) : editor.action === "target" ? (
              <>
                <p>
                  A nova meta vale a partir de amanhã. A de hoje continua igual.
                </p>
                <Amount
                  label={"Nova meta em " + units[editor.habit.unit]}
                  min={1}
                  value={editor.habit.nextTarget ?? editor.habit.target}
                />
              </>
            ) : (
              <p>
                O hábito sai da rotina amanhã. Os registros anteriores serão
                mantidos.
              </p>
            )}
          </>
        )}
        {children}
        <div className="dialog-actions">
          <button type="button" disabled={busy} onClick={close}>
            Cancelar
          </button>
          <button type="submit" disabled={blocked} className="primary">
            {busy
              ? "Aguarde…"
              : action === "archive"
                ? "Arquivar"
                : action === "create"
                  ? "Criar hábito"
                  : "Salvar"}
          </button>
        </div>
      </form>
    </dialog>
  );
}

function Amount({
  label,
  min,
  value,
}: {
  label: string;
  min: number;
  value?: number;
}) {
  return (
    <label>
      {label}
      <input
        type="number"
        inputMode="numeric"
        required
        min={min}
        max={2147483647}
        name="amount"
        defaultValue={value}
      />
    </label>
  );
}
