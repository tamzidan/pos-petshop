<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { formatCurrency } from "../lib/utils/format.js";

    let revenue = $state(null);
    let loading = $state(true);

    $effect(() => {
        loadDashboard();
    });

    async function loadDashboard() {
        try {
            const res = await api.get("/reports/revenue");
            if (res.success) revenue = res.data;
        } catch (e) {}
        loading = false;
    }
</script>

<div>
    <h1 style="margin-bottom:0.5rem">
        Selamat datang, {authStore.user?.full_name}
    </h1>
    <p style="margin-bottom:2rem;color:var(--text-muted)">
        {authStore.user?.branch_name}
    </p>

    {#if loading}
        <div class="loading-page"><div class="spinner"></div></div>
    {:else}
        <div class="stats-grid">
            <div class="stat-card">
                <div class="stat-label">Total Transaksi</div>
                <div class="stat-value">{revenue?.total_transactions || 0}</div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Total Pendapatan</div>
                <div class="stat-value">
                    {formatCurrency(revenue?.total_revenue || 0)}
                </div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Total Diskon</div>
                <div class="stat-value">
                    {formatCurrency(revenue?.total_discount || 0)}
                </div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Rata-rata Transaksi</div>
                <div class="stat-value">
                    {formatCurrency(revenue?.average_transaction || 0)}
                </div>
            </div>
        </div>
    {/if}
</div>
