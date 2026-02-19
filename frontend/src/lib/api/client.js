// Di development: '/api' (di-proxy oleh Vite ke backend:8080)
// Di production: set VITE_API_URL=https://your-backend.up.railway.app/api saat build
const API_URL = import.meta.env.VITE_API_URL || '/api';

function getToken() {
    return localStorage.getItem('access_token');
}

async function request(method, path, body = null) {
    const headers = { 'Content-Type': 'application/json' };
    const token = getToken();
    if (token) headers['Authorization'] = `Bearer ${token}`;

    const opts = { method, headers };
    if (body) opts.body = JSON.stringify(body);

    const res = await fetch(`${API_URL}${path}`, opts);

    if (res.status === 401) {
        // Try refreshing token
        const refreshed = await refreshToken();
        if (refreshed) {
            headers['Authorization'] = `Bearer ${getToken()}`;
            const retry = await fetch(`${API_URL}${path}`, { ...opts, headers });
            return retry.json();
        }
        localStorage.removeItem('access_token');
        localStorage.removeItem('refresh_token');
        window.location.hash = '#/login';
        throw new Error('Unauthorized');
    }

    return res.json();
}

async function refreshToken() {
    const rt = localStorage.getItem('refresh_token');
    if (!rt) return false;
    try {
        const res = await fetch(`${API_URL}/auth/refresh`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: rt }),
        });
        if (!res.ok) return false;
        const data = await res.json();
        if (data.success && data.data.access_token) {
            localStorage.setItem('access_token', data.data.access_token);
            return true;
        }
        return false;
    } catch {
        return false;
    }
}

export const api = {
    get: (path) => request('GET', path),
    post: (path, body) => request('POST', path, body),
    put: (path, body) => request('PUT', path, body),
    delete: (path) => request('DELETE', path),
};

export function setTokens(access, refresh) {
    localStorage.setItem('access_token', access);
    localStorage.setItem('refresh_token', refresh);
}

export function clearTokens() {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
}

export function isLoggedIn() {
    return !!localStorage.getItem('access_token');
}
