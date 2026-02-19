<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";
    import { formatDateTime } from "../lib/utils/format.js";

    let transfers = $state([]);
    let branches = $state([]);
    let products = $state([]);
    let loading = $state(true);
    let showModal = $state(false);
    let statusFilter = $state("");
    let form = $state({
        from_branch_id: "",
        to_branch_id: "",
        product_id: "",
        quantity: 1,
        notes: "",
    });

    $effect(() => {
        loadAll();
    });

    async function loadAll() {
        loading = true;
        const [tRes, bRes, pRes] = await Promise.all([
            api.get(
                "/inventory/transfers" +
                    (statusFilter ? `?status=${statusFilter}` : ""),
            ),
            api.get("/branches"),
            api.get("/products"),
        ]);
        if (tRes.success) transfers = tRes.data || [];
        if (bRes.success) branches = bRes.data || [];
        if (pRes.success) products = pRes.data || [];
        loading = false;
    }

    function openCreate() {
        form = {
            from_branch_id: branches[0]?.id || "",
            to_branch_id: branches[1]?.id || branches[0]?.id || "",
            product_id: products[0]?.id || "",
            quantity: 1,
            notes: "",
        };
        showModal = true;
    }

    async function save() {
        const res = await api.post("/inventory/transfers", {
            ...form,
            quantity: parseInt(form.quantity),
        });
        if (res.success) {
            toastStore.success("Transfer request dibuat");
            showModal = false;
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    async function approve(id, status) {
        const res = await api.put("/inventory/transfers/" + id, { status });
        if (res.success) {
            toastStore.success("Transfer " + status);
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    function onFilterChange() {
        loadAll();
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <div style="display:flex;align-items:center;gap:1rem">
                <h3 class="card-title">Transfer Inventori</h3>
                <select
                    class="form-select"
                    style="max-width:160px"
                    bind:value={statusFilter}
                    onchange={onFilterChange}
                >
                    <option value="">Semua</option>
                    <option value="pending">Pending</option>
                    <option value="approved">Approved</option>
                    <option value="rejected">Rejected</option>
                </select>
            </div>
            {#if authStore.hasPermission("inventory.transfer")}
                <button class="btn btn-primary btn-sm" onclick={openCreate}
                    >+ Request Transfer</button
                >
            {/if}
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !transfers.length}
            <div class="empty-state"><p>Belum ada transfer</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>Produk</th><th>Dari</th><th>Ke</th><th>Qty</th
                            ><th>Status</th><th>Diminta Oleh</th><th>Tanggal</th
                            ><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each transfers as t}
                            <tr>
                                <td style="color:var(--text-primary)"
                                    >{t.product_name}</td
                                >
                                <td>{t.from_branch_name}</td>
                                <td>{t.to_branch_name}</td>
                                <td style="font-weight:600">{t.quantity}</td>
                                <td>
                                    <span
                                        class="badge"
                                        class:badge-warning={t.status ===
                                            "pending"}
                                        class:badge-success={t.status ===
                                            "approved"}
                                        class:badge-danger={t.status ===
                                            "rejected"}>{t.status}</span
                                    >
                                </td>
                                <td>{t.requested_by_name}</td>
                                <td style="font-size:0.8rem"
                                    >{formatDateTime(t.created_at)}</td
                                >
                                <td>
                                    {#if t.status === "pending" && authStore.hasPermission("inventory.approve")}
                                        <div style="display:flex;gap:0.5rem">
                                            <button
                                                class="btn btn-success btn-sm"
                                                onclick={() =>
                                                    approve(t.id, "approved")}
                                                >Approve</button
                                            >
                                            <button
                                                class="btn btn-danger btn-sm"
                                                onclick={() =>
                                                    approve(t.id, "rejected")}
                                                >Reject</button
                                            >
                                        </div>
                                    {/if}
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
        {/if}
    </div>
</div>

{#if showModal}
    <div class="modal-overlay" onclick={() => (showModal = false)}>
        <div class="modal" onclick={(e) => e.stopPropagation()}>
            <div class="modal-header">
                <h3 class="modal-title">Request Transfer</h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-group">
                <label class="form-label">Produk</label>
                <select class="form-select" bind:value={form.product_id}>
                    {#each products as p}<option value={p.id}
                            >{p.name} ({p.sku})</option
                        >{/each}
                </select>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Dari Cabang</label>
                    <select
                        class="form-select"
                        bind:value={form.from_branch_id}
                    >
                        {#each branches as b}<option value={b.id}
                                >{b.name}</option
                            >{/each}
                    </select>
                </div>
                <div class="form-group">
                    <label class="form-label">Ke Cabang</label>
                    <select class="form-select" bind:value={form.to_branch_id}>
                        {#each branches as b}<option value={b.id}
                                >{b.name}</option
                            >{/each}
                    </select>
                </div>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Jumlah</label>
                    <input
                        class="form-input"
                        type="number"
                        bind:value={form.quantity}
                        min="1"
                    />
                </div>
            </div>
            <div class="form-group">
                <label class="form-label">Catatan</label>
                <textarea class="form-textarea" bind:value={form.notes}
                ></textarea>
            </div>
            <div class="modal-footer">
                <button
                    class="btn btn-secondary"
                    onclick={() => (showModal = false)}>Batal</button
                >
                <button class="btn btn-primary" onclick={save}
                    >Kirim Request</button
                >
            </div>
        </div>
    </div>
{/if}
