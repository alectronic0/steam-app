import { fireEvent, render, screen } from '@testing-library/react';
import App, { compareUrl, isMultiplayer } from './App';

describe('App', () => {
  it('renders two inputs by default', () => {
    render(<App />);
    expect(screen.getAllByPlaceholderText(/Steam name/i)).toHaveLength(2);
  });

  it('adds a third person', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: /Add person/i }));
    expect(screen.getAllByPlaceholderText(/Steam name/i)).toHaveLength(3);
  });

  it('asks for two names before comparing', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: /Compare Libraries/i }));
    expect(screen.getByText(/at least two/i)).toBeInTheDocument();
  });
});

describe('helpers', () => {
  it('builds a repeated u= query', () => {
    expect(compareUrl(['a b', 'c'])).toBe('/api/compare?u=a+b&u=c');
  });

  it('detects multiplayer categories', () => {
    const base = { appId: 1, name: 'x', iconUrl: '', owners: [], playtimeMinutes: {} };
    expect(isMultiplayer({ ...base, categories: ['Online Co-op'] })).toBe(true);
    expect(isMultiplayer({ ...base, categories: ['Single-player'] })).toBe(false);
  });
});
