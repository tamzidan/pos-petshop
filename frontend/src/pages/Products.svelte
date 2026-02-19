<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";
    import { formatCurrency } from "../lib/utils/format.js";

    let products = $state([]);
    let loading = $state(true);
    let showModal = $state(false);
    let editing = $state(null);
    let search = $state("");
    let form = $state({
        sku: "",
        name: "",
        description: "",
        price: 0,
        category: "",
        unit: "pcs",
    });

    $effect(() => {
        loadProducts();
    });

    async function loadProducts() {
        loading = true;
        const q = search ? `?search=${encodeURIComponent(search)}` : "";
        const res = await api.get("/products" + q);
        if (res.success) products = res.data || [];
        loading = false;
    }

    function openCreate() {
        editing = null;
        form = {
            sku: "",
            name: "",
            description: "",
            price: 0,
            category: "",
            unit: "pcs",
        };
        showModal = true;
    }
    function openEdit(p) {
        editing = p;
        form = {
            sku: p.sku,
            name: p.name,
            description: p.description,
            price: p.price,
            category: p.category,
            unit: p.unit,
        };
        showModal = true;
    }

    async function save() {
        const data = { ...form, price: parseFloat(form.price) };
        let res;
        if (editing) {
            res = await api.put("/products/" + editing.id, data);
        } else {
            res = await api.post("/products", data);
        }
        if (res.success) {
            toastStore.success(
                editing ? "Produk diperbarui" : "Produk ditambahkan",
            );
            showModal = false;
            loadProducts();
        } else {
            toastStore.error(res.error);
        }
    }

    async function remove(id) {
        if (!confirm("Nonaktifkan produk ini?")) return;
        const res = await api.delete("/products/" + id);
        if (res.success) {
            toastStore.success("Produk dinonaktifkan");
            loadProducts();
        } else {
            toastStore.error(res.error);
        }
    }

    let searchTimeout;
    function onSearch(e) {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(loadProducts, 300);
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <div style="display:flex;align-items:center;gap:1rem">
                <h3 class="card-title">Daftar Produk</h3>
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
            {#if authStore.hasPermission("product.create")}
                <button class="btn btn-primary btn-sm" onclick={openCreate}
                    >+ Tambah Produk</button
                >
            {/if}
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !products.length}
            <div class="empty-state"><p>Belum ada produk</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>SKU</th><th>Nama</th><th>Kategori</th><th
                                >Harga</th
                            ><th>Satuan</th><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each products as p}
                            <tr>
                                <td
                                    style="font-family:monospace;font-size:0.8rem"
                                    >{p.sku}</td
                                >
                                <td
                                    style="color:var(--text-primary);font-weight:500"
                                    >{p.name}</td
                                >
                                <td
                                    ><span class="badge badge-default"
                                        >{p.category || "-"}</span
                                    ></td
                                >
                                <td style="font-weight:600"
                                    >{formatCurrency(p.price)}</td
                                >
                                <td>{p.unit}</td>
                                <td>
                                    <div style="display:flex;gap:0.5rem">
                                        {#if authStore.hasPermission("product.update")}<button
                                                class="btn btn-secondary btn-sm"
                                                onclick={() => openEdit(p)}
                                                >Edit</button
                                            >{/if}
                                        {#if authStore.hasPermission("product.delete")}<button
                                                class="btn btn-danger btn-sm"
                                                onclick={() => remove(p.id)}
                                                >Hapus</button
                                            >{/if}
                                    </div>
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
                <h3 class="modal-title">
                    {editing ? "Edit Produk" : "Tambah Produk"}
                </h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">SKU</label>
                    <input
                        class="form-input"
                        bind:value={form.sku}
                        placeholder="PRD-001"
                        required
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">Nama Produk</label>
                    <input class="form-input" bind:value={form.name} required />
                </div>
            </div>
            <div class="form-group">
                <label class="form-label">Deskripsi</label>
                <textarea class="form-textarea" bind:value={form.description}
                ></textarea>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Harga</label>
                    <input
                        class="form-input"
                        type="number"
                        bind:value={form.price}
                        min="0"
                        required
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">Kategori</label>
                    <input
                        class="form-input"
                        bind:value={form.category}
                        placeholder="Makanan, Aksesoris, dll"
                    />
                </div>
            </div>
            <div class="form-group">
                <label class="form-label">Satuan</label>
                <input
                    class="form-input"
                    bind:value={form.unit}
                    placeholder="pcs, kg, liter"
                />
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
