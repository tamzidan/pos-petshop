<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let inventory = $state([]);
    let branches = $state([]);
    let selectedBranch = $state("");
    let loading = $state(true);
    let showModal = $state(false);
    let editItem = $state(null);
    let form = $state({ stock: 0, min_stock: 0 });
    let search = $state("");

    $effect(() => {
        loadBranches();
    });

    async function loadBranches() {
        const res = await api.get("/branches");
        if (res.success) {
            branches = res.data || [];
            selectedBranch = authStore.user?.branch_id || branches[0]?.id || "";
            loadInventory();
        }
    }

    async function loadInventory() {
        if (!selectedBranch) return;
        loading = true;
        const q = search ? `?search=${encodeURIComponent(search)}` : "";
        const res = await api.get("/inventory/branch/" + selectedBranch + q);
        if (res.success) inventory = res.data || [];
        loading = false;
    }

    function openEdit(item) {
        editItem = item;
        form = { stock: item.stock, min_stock: item.min_stock };
        showModal = true;
    }

    async function save() {
        const res = await api.put(
            `/inventory/${editItem.product_id}/${editItem.branch_id}`,
            {
                stock: parseInt(form.stock),
                min_stock: parseInt(form.min_stock),
            },
        );
        if (res.success) {
            toastStore.success("Stock diperbarui");
            showModal = false;
            loadInventory();
        } else {
            toastStore.error(res.error);
        }
    }

    function onBranchChange() {
        loadInventory();
    }

    let searchTimeout;
    function onSearch() {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(loadInventory, 300);
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <div style="display:flex;align-items:center;gap:1rem">
                <h3 class="card-title">Inventori</h3>
                <select
                    class="form-select"
                    style="max-width:200px"
                    bind:value={selectedBranch}
                    onchange={onBranchChange}
                >
                    {#each branches as b}<option value={b.id}>{b.name}</option
                        >{/each}
                </select>
                <div class="search-bar">
                    <svg
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        ><circle cx="11" cy="11" r="8" /><path
                            d="m21 21-4.3-4.3"
                        /></svg
                    >
                    <input
                        class="form-input"
                        bind:value={search}
                        oninput={onSearch}
                        placeholder="Cari produk..."
                    />
                </div>
            </div>
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !inventory.length}
            <div class="empty-state">
                <p>Belum ada data inventori untuk cabang ini</p>
            </div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>SKU</th><th>Produk</th><th>Stock</th><th
                                >Min Stock</th
                            ><th>Status</th><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each inventory as inv}
                            <tr>
                                <td
                                    style="font-family:monospace;font-size:0.8rem"
                                    >{inv.product_sku}</td
                                >
                                <td
                                    style="color:var(--text-primary);font-weight:500"
                                    >{inv.product_name}</td
                                >
                                <td style="font-weight:600">{inv.stock}</td>
                                <td>{inv.min_stock}</td>
                                <td>
                                    {#if inv.stock <= inv.min_stock}
                                        <span class="badge badge-danger"
                                            >Low Stock</span
                                        >
                                    {:else}
                                        <span class="badge badge-success"
                                            >OK</span
                                        >
                                    {/if}
                                </td>
                                <td>
                                    {#if authStore.hasPermission("inventory.update", selectedBranch)}
                                        <button
                                            class="btn btn-secondary btn-sm"
                                            onclick={() => openEdit(inv)}
                                            >Update</button
                                        >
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

{#if showModal && editItem}
    <div class="modal-overlay" onclick={() => (showModal = false)}>
        <div class="modal" onclick={(e) => e.stopPropagation()}>
            <div class="modal-header">
                <h3 class="modal-title">
                    Update Stock — {editItem.product_name}
                </h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Stock</label>
                    <input
                        class="form-input"
                        type="number"
                        bind:value={form.stock}
                        min="0"
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">Minimum Stock</label>
                    <input
                        class="form-input"
                        type="number"
                        bind:value={form.min_stock}
                        min="0"
                    />
                </div>
            </div>
            <div class="modal-footer">
                <button
                    class="btn btn-secondary"
                    onclick={() => (showModal = false)}>Batal</button
                >
                <button class="btn btn-primary" onclick={save}>Simpan</button>
            </div>
        </div>
    </div>
{/if}
