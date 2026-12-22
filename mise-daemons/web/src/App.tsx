import { action, createMemo, isPending, Loading, refresh } from "solid-js";
import "./App.css";

type Counts = {
  api_port: string;
  pg_port: string;
  redis_url: string;
  postgres_hits: number;
  redis_hits: number;
};

// ビルド時に埋め込まれる。開発中は mise.toml の [env] が API_PORT から組み立てる
const API_URL = import.meta.env.VITE_API_URL;

async function request(path: string, init?: RequestInit): Promise<Counts> {
  const res = await fetch(`${API_URL}${path}`, init);
  if (!res.ok) throw new Error(`${res.status} ${await res.text()}`);
  return res.json();
}

export default function App() {
  const counts = createMemo(() => request("/counts"));

  const hit = action(function* () {
    yield request("/hits", { method: "POST" });
    yield refresh(counts);
  });

  return (
    <main class="main">
      <h1>mise daemons</h1>
      <Loading fallback={<p>読み込み中…</p>}>
        <dl class="counts">
          <dt>postgres</dt>
          <dd>{counts().postgres_hits}</dd>
          <dt>redis</dt>
          <dd>{counts().redis_hits}</dd>
        </dl>
        <button class="hit" disabled={isPending(() => counts())} onClick={() => hit()}>
          +1
        </button>
        <p class="ports">
          api :{counts().api_port} / postgres :{counts().pg_port} / {counts().redis_url}
        </p>
      </Loading>
    </main>
  );
}
