import { useEffect, useState } from "react";
import {
  Check,
  ChevronLeft,
  ChevronRight,
  Flame,
  Target,
  ChartNoAxesCombined,
  CalendarDays,
} from "lucide-react";
import { pillars } from "./pillars";
import "./history.css";

type Query = { period: "week" | "month"; anchor?: string; pillar?: string };
type Period = {
  start: string;
  end: string;
  completed: number;
  planned: number;
  percent: number | null;
};
const units = {
  cups: "copos",
  minutes: "minutos",
  portions: "porções",
  check: "",
};
type Item = {
  id: number;
  name: string;
  pillar: string;
  unit: keyof typeof units;
  target: number;
  total: number;
  done: boolean;
};
type Day = {
  date: string;
  percent: number | null;
  completed: number;
  habits: Item[];
};
type Report = {
  current: Period;
  previous: Period;
  partial: boolean;
  today: string;
  days: Day[];
  difference: number | null;
  streak: number;
};

const date = (value: string) => new Date(value + "T00:00:00Z");
function format(value: string, options: Intl.DateTimeFormatOptions) {
  return date(value).toLocaleDateString("pt-BR", {
    ...options,
    timeZone: "UTC",
  });
}
const short = (value: string) =>
  format(value, { day: "2-digit", month: "short" });
const full = (value: string) =>
  format(value, { day: "numeric", month: "long", year: "numeric" });
function shift(value: string, days: number) {
  const d = date(value);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}
function dayStatus(day: Day) {
  if (day.percent === null) return "Sem metas";
  return day.completed + " de " + day.habits.length;
}

export function History({ onExpired }: { onExpired: () => void }) {
  const [query, setQuery] = useState<Query>({ period: "week" });
  const [report, setReport] = useState<Report>();
  const [selection, select] = useState("");
  const [error, setError] = useState(false);
  useEffect(() => {
    const abort = new AbortController();
    async function load() {
      setError(false);
      setReport(undefined);
      try {
        const response = await fetch("/api/habits/history", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          signal: abort.signal,
          body: JSON.stringify({
            ...query,
            zone: Intl.DateTimeFormat().resolvedOptions().timeZone,
          }),
        });
        if (response.status === 401) {
          onExpired();
          return;
        }
        if (!response.ok) throw Error();
        const data: Report = await response.json();
        if (!abort.signal.aborted) {
          setReport(data);
          select(query.anchor ?? data.current.end);
        }
      } catch {
        if (!abort.signal.aborted) setError(true);
      }
    }
    void load();
    return () => abort.abort();
  }, [query]);

  if (error)
    return (
      <div className="load-error">
        <p role="alert">Não foi possível consultar o histórico.</p>
        <button onClick={() => setQuery({ ...query })}>Tentar novamente</button>
      </div>
    );
  if (!report) return <p role="status">Carregando histórico…</p>;
  const { current, previous, days, difference, streak, partial } = report;
  const monthly = query.period === "month";
  const selected =
    days.find((day) => day.date === selection) ?? days[days.length - 1];
  const offset = (date(current.start).getUTCDay() + 6) % 7;
  const title = monthly
    ? format(current.start, { month: "long", year: "numeric" })
    : short(current.start) +
      " – " +
      short(current.end) +
      " " +
      current.end.slice(0, 4);
  const changePeriod = (period: Query["period"]) =>
    setQuery({ ...query, period, anchor: partial ? undefined : selected.date });
  return (
    <div className="history">
      <div className="history-head">
        <h1>Histórico</h1>
        <div className="period-toggle" role="group" aria-label="Período">
          <button aria-pressed={!monthly} onClick={() => changePeriod("week")}>
            Semana
          </button>
          <button aria-pressed={monthly} onClick={() => changePeriod("month")}>
            Mês
          </button>
        </div>
        <select
          aria-label="Filtrar por pilar"
          value={query.pillar ?? ""}
          onChange={(e) =>
            setQuery({ ...query, pillar: e.target.value || undefined })
          }
        >
          <option value="">Todos os pilares</option>
          {pillars.map(([id, label]) => (
            <option key={id} value={id}>
              {label}
            </option>
          ))}
        </select>
      </div>
      <div className="history-controls">
        <button
          aria-label="Período anterior"
          onClick={() =>
            setQuery({ ...query, anchor: shift(current.start, -1) })
          }
        >
          <ChevronLeft />
        </button>
        <h2>{title}</h2>
        <button
          aria-label="Próximo período"
          disabled={partial}
          onClick={() => setQuery({ ...query, anchor: shift(current.end, 1) })}
        >
          <ChevronRight />
        </button>
        {partial ? (
          <span>Parcial até hoje</span>
        ) : (
          <button
            className="back-now"
            onClick={() => setQuery({ ...query, anchor: undefined })}
          >
            Voltar para hoje
          </button>
        )}
      </div>
      <div className="stats" aria-live="polite">
        <div>
          <span>
            <Target size={18} />
            Metas cumpridas
          </span>
          <strong>
            {current.percent === null ? "Sem metas" : current.percent + "%"}
          </strong>
          <p>
            {current.planned
              ? current.completed + " de " + current.planned + " metas"
              : "Nenhuma meta neste período."}
          </p>
        </div>
        <div>
          <span>
            <ChartNoAxesCombined size={18} />
            Comparação
          </span>
          <strong>
            {difference === null
              ? "Sem base"
              : (difference > 0 ? "+" : "") + difference + " p.p."}
          </strong>
          <p>
            {short(previous.start)} – {short(previous.end)} ·{" "}
            {previous.percent === null ? "sem metas" : previous.percent + "%"}
          </p>
        </div>
        <div>
          <span>
            <Flame size={18} />
            Sequência atual
          </span>
          <strong>{streak === 1 ? "1 dia" : streak + " dias"}</strong>
          <p>Todos os pilares, sem filtros</p>
        </div>
      </div>
      <div className="history-body">
        <div className="calendar-panel">
          <h2>
            <CalendarDays size={20} /> Calendário
          </h2>
          <div className="day-grid">
            {["Seg", "Ter", "Qua", "Qui", "Sex", "Sáb", "Dom"].map((d) => (
              <span key={d}>{d}</span>
            ))}
            {Array.from({ length: offset }, (_, i) => (
              <i aria-hidden="true" key={i} />
            ))}
            {days.map((d) => (
              <button
                key={d.date}
                aria-pressed={selected.date === d.date}
                aria-label={full(d.date) + ", " + dayStatus(d)}
                data-state={
                  d.percent === null
                    ? "empty"
                    : d.completed === d.habits.length
                      ? "full"
                      : d.completed
                        ? "some"
                        : "none"
                }
                onClick={() => select(d.date)}
              >
                <b>{Number(d.date.slice(-2))}</b>
                <small>
                  {d.percent === null
                    ? "—"
                    : d.completed + "/" + d.habits.length}
                </small>
              </button>
            ))}
          </div>
          <p className="legend">
            Metas cumpridas / previstas · Traço indica dia sem metas.
          </p>
        </div>
        <div className="detail-panel" aria-live="polite">
          <span className="eyebrow">Detalhe do dia</span>
          <h2>{full(selected.date)}</h2>
          {selected.habits.length === 0 ? (
            <p>Sem metas para esta data{query.pillar ? " neste pilar" : ""}.</p>
          ) : (
            <ul>
              {selected.habits.map((h) => {
                const [, label, Icon] = pillars.find(
                  ([key]) => key === h.pillar,
                )!;
                return (
                  <li key={h.id}>
                    <Icon size={20} />
                    <div>
                      <small>{label}</small>
                      <h3>{h.name}</h3>
                      <p>
                        {h.unit === "check"
                          ? h.done
                            ? "Concluído"
                            : "Não concluído"
                          : h.total + " de " + h.target + " " + units[h.unit]}
                      </p>
                    </div>
                    {h.done && <Check size={19} aria-label="Meta cumprida" />}
                  </li>
                );
              })}
            </ul>
          )}
          {selected.date === report.today && <a href="#hoje">Ir para Hoje →</a>}
        </div>
      </div>
    </div>
  );
}
