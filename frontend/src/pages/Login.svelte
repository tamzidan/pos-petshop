<script>
    import { api, setTokens } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let { navigate } = $props();
    let username = $state("");
    let password = $state("");
    let loading = $state(false);
    let error = $state("");

    async function handleLogin(e) {
        e.preventDefault();
        loading = true;
        error = "";
        try {
            const res = await api.post("/auth/login", { username, password });
            if (res.success) {
                setTokens(res.data.access_token, res.data.refresh_token);
                const me = await api.get("/auth/me");
                authStore.setUser(me.data.user, me.data.permissions);
                toastStore.success("Selamat datang, " + me.data.user.full_name);
                navigate("dashboard");
            } else {
                error = res.error || "Login gagal";
            }
        } catch (e) {
            error = "Koneksi gagal";
        }
        loading = false;
    }
</script>

<div class="auth-page">
    <div class="auth-card">
        <div class="auth-header">
            <h1>POS</h1>
            <p>Masuk ke akun Anda</p>
        </div>
        {#if error}
            <div
                style="background:rgba(239,68,68,0.1);border:1px solid rgba(239,68,68,0.3);color:var(--danger);padding:0.75rem;border-radius:var(--radius-sm);margin-bottom:1rem;font-size:0.85rem"
            >
                {error}
            </div>
        {/if}
        <form onsubmit={handleLogin}>
            <div class="form-group">
                <label class="form-label">Username</label>
                <input
                    class="form-input"
                    type="text"
                    bind:value={username}
                    placeholder="Masukkan username"
                    required
                />
            </div>
            <div class="form-group">
                <label class="form-label">Password</label>
                <input
                    class="form-input"
                    type="password"
                    bind:value={password}
                    placeholder="Masukkan password"
                    required
                />
            </div>
            <button
                class="btn btn-primary btn-lg"
                style="width:100%"
                type="submit"
                disabled={loading}
            >
                {loading ? "Memproses..." : "Masuk"}
            </button>
        </form>
        <div class="auth-footer">
            Belum punya akun? <a href="#/register">Daftar disini</a>
        </div>
    </div>
</div>
