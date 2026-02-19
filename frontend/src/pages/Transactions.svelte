<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";
    import { formatCurrency, formatDateTime } from "../lib/utils/format.js";

    let transactions = $state([]);
    let branches = $state([]);
    let loading = $state(true);
    let selectedBranch = $state("");
    let page = $state(1);
    let totalPages = $state(1);
    let showDetail = $state(null);

    $effect(() => {
        loadBranches();
    });

    async function loadBranches() {
        const res = await api.get("/branches");
        if (res.success) {
            branches = res.data || [];
            selectedBranch = authStore.user?.branch_id || branches[0]?.id || "";
        }
        loadTransactions();
    }

    async function loadTransactions() {
        loading = true;
        const params = new URLSearchParams({
            page: String(page),
            limit: "20",
        });
        if (selectedBranch) params.set("branch_id", selectedBranch);
        const res = await api.get("/transactions?" + params.toString());
        if (res.success) {
            transactions = res.data || [];
            totalPages = Math.ceil((res.total || 1) / (res.limit || 20));
        }
        loading = false;
    }

    async function viewDetail(id) {
        const res = await api.get("/transactions/" + id);
        if (res.success) showDetail = res.data;
    }

    async function voidTx(id) {
        if (!confirm("Void transaksi ini? Stock akan dikembalikan.")) return;
        const res = await api.put("/transactions/" + id + "/void");
        if (res.success) {
            toastStore.success("Transaksi di-void");
            loadTransactions();
            showDetail = null;
        } else {
            toastStore.error(res.error);
        }
    }

    function onBranchChange() {
        page = 1;
        loadTransactions();
    }
    function setPage(p) {
        page = p;
        loadTransactions();
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <div style="display:flex;align-items:center;gap:1rem">
                <h3 class="card-title">Riwayat Transaksi</h3>
                <select
                    class="form-select"
                    style="max-width:200px"
                    bind:value={selectedBranch}
                    onchange={onBranchChange}
                >
                    <option value="">Semua cabang</option>
                    {#each branches as b}<option value={b.id}>{b.name}</option
                        >{/each}
                </select>
            </div>
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !transactions.length}
            <div class="empty-state"><p>Belum ada transaksi</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>Invoice</th><th>Tanggal</th><th>Cabang</th><th
                                >Kasir</th
                            ><th>Total</th><th>Bayar</th><th>Status</th><th
                                >Aksi</th
                            ></tr
                        ></thead
                    >
                    <tbody>
                        {#each transactions as t}
                            <tr>
                                <td
                                    style="font-family:monospace;font-size:0.8rem"
                                    >{t.invoice_number}</td
                                >
                                <td style="font-size:0.8rem"
                                    >{formatDateTime(t.created_at)}</td
                                >
                                <td>{t.branch_name}</td>
                                <td>{t.cashier_name}</td>
                                <td style="font-weight:600"
                                    >{formatCurrency(t.total)}</td
                                >
                                <td>{t.payment_method}</td>
                                <td>
                                    {#if t.status === "voided"}
                                        <span class="badge badge-danger"
                                            >Void</span
                                        >
                                    {:else}
                                        <span class="badge badge-success"
                                            >Selesai</span
                                        >
                                    {/if}
                                </td>
                                <td>
                                    <div style="display:flex;gap:0.5rem">
                                        <button
                                            class="btn btn-secondary btn-sm"
                                            onclick={() => viewDetail(t.id)}
                                            >Detail</button
                                        >
                                        {#if t.status !== "voided" && authStore.hasPermission("transaction.void")}
                                            <button
                                                class="btn btn-danger btn-sm"
                                                onclick={() => voidTx(t.id)}
                                                >Void</button
                                            >
                                        {/if}
                                    </div>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            {#if totalPages > 1}
                <div class="pagination">
                    <button
                        disabled={page <= 1}
                        onclick={() => setPage(page - 1)}>←</button
                    >
                    {#each Array(totalPages) as _, i}
                        <button
                            class:active={page === i + 1}
                            onclick={() => setPage(i + 1)}>{i + 1}</button
                        >
                    {/each}
                    <button
                        disabled={page >= totalPages}
                        onclick={() => setPage(page + 1)}>→</button
                    >
                </div>
            {/if}
        {/if}
    </div>
</div>

{#if showDetail}
    <div class="modal-overlay" onclick={() => (showDetail = null)}>
        <div
            class="modal"
            style="max-width:600px"
            onclick={(e) => e.stopPropagation()}
        >
            <div class="modal-header">
                <h3 class="modal-title">Detail Transaksi</h3>
                <button class="modal-close" onclick={() => (showDetail = null)}
                    >×</button
                >
            </div>
            <div
                style="display:grid;grid-template-columns:1fr 1fr;gap:1rem;margin-bottom:1.5rem"
            >
                <div>
                    <div class="stat-label">Invoice</div>
                    <div style="font-weight:600;font-family:monospace">
                        {showDetail.invoice_number}
                    </div>
                </div>
                <div>
                    <div class="stat-label">Tanggal</div>
                    <div style="font-weight:500;font-size:0.85rem">
                        {formatDateTime(showDetail.created_at)}
                    </div>
                </div>
                <div>
                    <div class="stat-label">Kasir</div>
                    <div>{showDetail.cashier_name}</div>
                </div>
                <div>
                    <div class="stat-label">Pembayaran</div>
                    <div style="text-transform:capitalize">
                        {showDetail.payment_method}
                    </div>
                </div>
            </div>
            {#if showDetail.items?.length}
                <div class="table-container" style="margin-bottom:1rem">
                    <table>
                        <thead
                            ><tr
                                ><th>Produk</th><th>Qty</th><th>Harga</th><th
                                    >Subtotal</th
                                ></tr
                            ></thead
                        >
                        <tbody>
                            {#each showDetail.items as item}
                                <tr>
                                    <td>{item.product_name}</td>
                                    <td>{item.quantity}</td>
                                    <td>{formatCurrency(item.product_price)}</td
                                    >
                                    <td style="font-weight:600"
                                        >{formatCurrency(item.subtotal)}</td
                                    >
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            {/if}
            <div
                style="border-top:1px solid var(--border-color);padding-top:1rem"
            >
                <div class="pos-summary-row">
                    <span>Subtotal</span><span
                        >{formatCurrency(
                            showDetail.subtotal ||
                                showDetail.total + (showDetail.discount || 0),
                        )}</span
                    >
                </div>
                {#if showDetail.discount}<div class="pos-summary-row">
                        <span>Diskon</span><span
                            >-{formatCurrency(showDetail.discount)}</span
                        >
                    </div>{/if}
                <div class="pos-summary-row total">
                    <span>Total</span><span
                        >{formatCurrency(showDetail.total)}</span
                    >
                </div>
                <div class="pos-summary-row">
                    <span>Bayar</span><span
                        >{formatCurrency(showDetail.amount_paid)}</span
                    >
                </div>
                <div class="pos-summary-row">
                    <span>Kembalian</span><span
                        >{formatCurrency(showDetail.change_amount)}</span
                    >
                </div>
            </div>
        </div>
    </div>
{/if}
