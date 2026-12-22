// Which posted link brought this visitor: the first utm_source seen in this tab,
// kept so that reading another page before signing up doesn't lose it.
const KEY = 'ode-signup-source';

const fromUrl = () => new URLSearchParams(window.location.search).get('utm_source')?.trim().slice(0, 64) || '';

export function signupSource(): string {
  try { return sessionStorage.getItem(KEY) || fromUrl(); } catch { return fromUrl(); }
}

export function rememberSignupSource(): void {
  try { const source = signupSource(); if (source) sessionStorage.setItem(KEY, source); } catch { /* storage blocked: the URL still works */ }
}
