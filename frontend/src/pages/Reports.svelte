<script>
    import { api } from "../lib/api/client.js";
    import { formatCurrency, formatDate } from "../lib/utils/format.js";

    let activeTab = $state("daily");
    let loading = $state(false);

    // Daily Sales
    let dailyData = $state([]);
    let dailyBranch = $state("");

    // Top Products
    let topProducts = $state([]);

    // Revenue
    let revenueData = $state(null);

    // Branches
    let branches = $state([]);

    $effect(() => {
        loadBranches();
    });
    $effect(() => {
        loadTab();
    });

    async function loadBranches() {
        const res = await api.get("/branches");
        if (res.success) {
            branches = res.data || [];
        }
    }

    async function loadTab() {
        loading = true;
        if (activeTab === "daily") await loadDailySales();
        else if (activeTab === "top") await loadTopProducts();
        else if (activeTab === "revenue") await loadRevenue();
        loading = false;
    }

    async function loadDailySales() {
        const params = dailyBranch ? `?branch_id=${dailyBranch}` : "";
        const res = await api.get("/reports/daily-sales" + params);
        if (res.success) dailyData = res.data || [];
    }

    async function loadTopProducts() {
        const res = await api.get("/reports/top-products?limit=20");
        if (res.success) topProducts = res.data || [];
    }

    async function loadRevenue() {
        const res = await api.get("/reports/revenue");
        if (res.success) revenueData = res.data;
    }

    function setTab(tab) {
        activeTab = tab;
    }
</script>

<div>
    <div
        style="display:flex;gap:0.5rem;margin-bottom:1.5rem;border-bottom:1px solid var(--border-color);padding-bottom:0.5rem"
    >
        <button
            class="btn btn-ghost"
            class:active={activeTab === "daily"}
            onclick={() => setTab("daily")}>Penjualan Harian</button
        >
        <button
            class="btn btn-ghost"
            class:active={activeTab === "top"}
            onclick={() => setTab("top")}>Produk Terlaris</button
        >
        <button
            class="btn btn-ghost"
            class:active={activeTab === "revenue"}
            onclick={() => setTab("revenue")}>Pendapatan</button
        >
    </div>

    {#if loading}
        <div class="loading-page"><div class="spinner"></div></div>
    {:else if activeTab === "daily"}
        <div class="card">
            <div class="card-header">
                <h3 class="card-title">Penjualan Harian</h3>
                <select
                    class="form-select"
                    style="max-width:200px"
                    bind:value={dailyBranch}
                    onchange={loadDailySales}
                >
                    <option value="">Semua cabang</option>
                    {#each branches as b}<option value={b.id}>{b.name}</option
                        >{/each}
                </select>
            </div>
            {#if !dailyData.length}
                <div class="empty-state"><p>Belum ada data</p></div>
            {:else}
                <div class="table-container">
                    <table>
                        <thead
                            ><tr
                                ><th>Tanggal</th><th>Jumlah Transaksi</th><th
                                    >Total</th
                                ></tr
                            ></thead
                        >
                        <tbody>
                            {#each dailyData as d}
                                <tr>
                                    <td>{formatDate(d.date)}</td>
                                    <td>{d.total_transactions}</td>
                                    <td style="font-weight:600"
                                        >{formatCurrency(d.total_revenue)}</td
                                    >
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            {/if}
        </div>
    {:else if activeTab === "top"}
        <div class="card">
            <div class="card-header">
                <h3 class="card-title">Produk Terlaris</h3>
            </div>
            {#if !topProducts.length}
                <div class="empty-state"><p>Belum ada data</p></div>
            {:else}
                <div class="table-container">
                    <table>
                        <thead
                            ><tr
                                ><th>#</th><th>Produk</th><th>Total Terjual</th
                                ><th>Total Pendapatan</th></tr
                            ></thead
                        >
                        <tbody>
                            {#each topProducts as p, i}
                                <tr>
                                    <td style="color:var(--text-muted)"
                                        >{i + 1}</td
                                    >
                                    <td
                                        style="color:var(--text-primary);font-weight:500"
                                        >{p.product_name}</td
                                    >
                                    <td style="font-weight:600"
                                        >{p.total_sold}</td
                                    >
                                    <td style="font-weight:600"
                                        >{formatCurrency(p.total_revenue)}</td
                                    >
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            {/if}
        </div>
    {:else if activeTab === "revenue" && revenueData}
        <div class="stats-grid">
            <div class="stat-card">
                <div class="stat-label">Total Transaksi</div>
                <div class="stat-value">{revenueData.total_transactions}</div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Total Pendapatan</div>
                <div class="stat-value">
                    {formatCurrency(revenueData.total_revenue)}
                </div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Total Diskon</div>
                <div class="stat-value">
                    {formatCurrency(revenueData.total_discount)}
                </div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Rata-rata Transaksi</div>
                <div class="stat-value">
                    {formatCurrency(revenueData.average_transaction)}
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .btn-ghost.active {
        color: var(--text-primary);
        border-bottom: 2px solid var(--accent);
        border-radius: 0;
    }
</style>
