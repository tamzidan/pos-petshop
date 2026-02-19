<script>
    import { api, setTokens } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let { navigate } = $props();
    let tenantName = $state("");
    let fullName = $state("");
    let email = $state("");
    let phone = $state("");
    let username = $state("");
    let password = $state("");
    let loading = $state(false);
    let error = $state("");

    async function handleRegister(e) {
        e.preventDefault();
        loading = true;
        error = "";
        try {
            const res = await api.post("/auth/register", {
                tenant_name: tenantName,
                full_name: fullName,
                email,
                phone,
                username,
                password,
            });
            if (res.success) {
                setTokens(res.data.access_token, res.data.refresh_token);
                const me = await api.get("/auth/me");
                authStore.setUser(me.data.user, me.data.permissions);
                toastStore.success("Registrasi berhasil! Selamat datang.");
                navigate("dashboard");
            } else {
                error = res.error || "Registrasi gagal";
            }
        } catch (e) {
            error = "Koneksi gagal";
        }
        loading = false;
    }
</script>

<div class="auth-page">
    <div class="auth-card" style="max-width:480px">
        <div class="auth-header">
            <h1>POS</h1>
            <p>Daftarkan Pet Shop Anda</p>
        </div>
        {#if error}
            <div
                style="background:rgba(239,68,68,0.1);border:1px solid rgba(239,68,68,0.3);color:var(--danger);padding:0.75rem;border-radius:var(--radius-sm);margin-bottom:1rem;font-size:0.85rem"
            >
                {error}
            </div>
        {/if}
        <form onsubmit={handleRegister}>
            <div class="form-group">
                <label class="form-label">Nama Pet Shop</label>
                <input
                    class="form-input"
                    bind:value={tenantName}
                    placeholder="contoh: Happy Pets"
                    required
                />
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Nama Lengkap</label>
                    <input
                        class="form-input"
                        bind:value={fullName}
                        placeholder="Nama owner"
                        required
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">No. Telepon</label>
                    <input
                        class="form-input"
                        bind:value={phone}
                        placeholder="08xxx"
                    />
                </div>
            </div>
            <div class="form-group">
                <label class="form-label">Email</label>
                <input
                    class="form-input"
                    type="email"
                    bind:value={email}
                    placeholder="email@example.com"
                    required
                />
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Username</label>
                    <input
                        class="form-input"
                        bind:value={username}
                        placeholder="Min. 3 karakter"
                        required
                        minlength="3"
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">Password</label>
                    <input
                        class="form-input"
                        type="password"
                        bind:value={password}
                        placeholder="Min. 6 karakter"
                        required
                        minlength="6"
                    />
                </div>
            </div>
            <button
                class="btn btn-primary btn-lg"
                style="width:100%"
                type="submit"
                disabled={loading}
            >
                {loading ? "Memproses..." : "Daftar Sekarang"}
            </button>
        </form>
        <div class="auth-footer">
            Sudah punya akun? <a href="#/login">Masuk disini</a>
        </div>
    </div>
</div>
