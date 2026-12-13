import { useEffect, useMemo, useState } from 'react';
import './App.css';

interface Player {
  steamid: string;
  personaname: string;
  profileurl: string;
  avatarfull: string;
}

interface UserResult {
  input: string;
  player?: Player;
  gameCount: number;
  error?: string;
}

interface SharedGame {
  appId: number;
  name: string;
  iconUrl: string;
  owners: string[];
  playtimeMinutes: Record<string, number>;
  categories?: string[];
}

const MULTIPLAYER = ['Co-op', 'Multi-player', 'PvP'];

export const isMultiplayer = (g: SharedGame): boolean =>
  (g.categories ?? []).some((c) => MULTIPLAYER.some((m) => c.includes(m)));

export const compareUrl = (names: string[]): string => {
  const q = new URLSearchParams();
  names.forEach((n) => q.append('u', n));
  return `/api/compare?${q.toString()}`;
};

const namesFromUrl = (): string[] => {
  const names = new URLSearchParams(window.location.search).getAll('u');
  return names.length >= 2 ? names : ['', ''];
};

export default function App() {
  const [names, setNames] = useState<string[]>(namesFromUrl);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [users, setUsers] = useState<UserResult[]>([]);
  const [games, setGames] = useState<SharedGame[]>([]);
  const [minOwners, setMinOwners] = useState(0);
  const [multiOnly, setMultiOnly] = useState(false);

  const filled = names.map((n) => n.trim()).filter(Boolean);

  const handleCompare = async () => {
    if (filled.length < 2) {
      setError('Enter at least two Steam names');
      return;
    }
    setLoading(true);
    setError('');
    window.history.replaceState(null, '', `?${compareUrl(filled).split('?')[1]}`);
    try {
      const res = await fetch(compareUrl(filled));
      const data = await res.json();
      if (!res.ok) throw new Error(data.error ?? `API error ${res.status}`);
      setUsers(data.users);
      setGames(data.games);
      setMinOwners(data.users.filter((u: UserResult) => !u.error).length);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Comparison failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (namesFromUrl().filter(Boolean).length >= 2) handleCompare();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const loaded = users.filter((u) => !u.error);
  const nameOf = (id: string) =>
    loaded.find((u) => u.player?.steamid === id)?.player?.personaname ?? id;

  const shown = useMemo(
    () =>
      games
        .filter((g) => g.owners.length >= minOwners)
        .filter((g) => !multiOnly || isMultiplayer(g)),
    [games, minOwners, multiOnly]
  );

  const setName = (i: number, v: string) => setNames(names.map((n, j) => (j === i ? v : n)));

  return (
    <div className="container">
      <header>
        <h1>🎮 Steam Games Comparison</h1>
        <p>Find games you can play together. Nothing is saved.</p>
      </header>

      <div className="input-section">
        <div className="input-group">
          {names.map((n, i) => (
            <div key={i} className="name-row">
              <input
                type="text"
                placeholder={`Steam name, ID or profile URL ${i + 1}`}
                value={n}
                onChange={(e) => setName(i, e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleCompare()}
              />
              {names.length > 2 && (
                <button
                  className="remove"
                  aria-label={`Remove ${i + 1}`}
                  onClick={() => setNames(names.filter((_, j) => j !== i))}
                >
                  ×
                </button>
              )}
            </div>
          ))}
        </div>
        {names.length < 8 && (
          <button className="secondary" onClick={() => setNames([...names, ''])}>
            + Add person
          </button>
        )}
        <button onClick={handleCompare} disabled={loading}>
          {loading ? 'Comparing...' : 'Compare Libraries'}
        </button>
      </div>

      {error && <div className="error">{error}</div>}

      {users.length > 0 && (
        <>
          <div className="users-section">
            {users.map((u) => (
              <div key={u.input} className={`user-card${u.error ? ' failed' : ''}`}>
                {u.player?.avatarfull && <img src={u.player.avatarfull} alt="" />}
                <h3>{u.player?.personaname ?? u.input}</h3>
                <p>{u.error ?? `${u.gameCount} games`}</p>
              </div>
            ))}
          </div>

          <div className="filters">
            <label>
              Owned by at least
              <select value={minOwners} onChange={(e) => setMinOwners(Number(e.target.value))}>
                {loaded.slice(1).map((_, i) => (
                  <option key={i} value={i + 2}>
                    {i + 2} of {loaded.length}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <input
                type="checkbox"
                checked={multiOnly}
                onChange={(e) => setMultiOnly(e.target.checked)}
              />
              Co-op &amp; multiplayer only
            </label>
          </div>

          <div className="games-section">
            <h2>Shared Games ({shown.length})</h2>
            {shown.length === 0 ? (
              <p>No shared games match.</p>
            ) : (
              <div className="games-grid">
                {shown.map((g) => (
                  <a
                    key={g.appId}
                    className="game-card"
                    href={`https://store.steampowered.com/app/${g.appId}`}
                    target="_blank"
                    rel="noreferrer"
                  >
                    <img
                      src={`https://cdn.cloudflare.steamstatic.com/steam/apps/${g.appId}/capsule_184x69.jpg`}
                      alt=""
                    />
                    <h4>{g.name}</h4>
                    <p className="owners">
                      {g.owners
                        .map((o) => `${nameOf(o)} ${Math.round((g.playtimeMinutes[o] ?? 0) / 60)}h`)
                        .join(' · ')}
                    </p>
                    {isMultiplayer(g) && <span className="tag multiplayer">Multiplayer</span>}
                  </a>
                ))}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}
