<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let branches = $state([]);
    let loading = $state(true);
    let showModal = $state(false);
    let editing = $state(null);
    let form = $state({ name: "", address: "", phone: "" });

    $effect(() => {
        loadBranches();
    });

    async function loadBranches() {
        loading = true;
        const res = await api.get("/branches");
        if (res.success) branches = res.data || [];
        loading = false;
    }

    function openCreate() {
        editing = null;
        form = { name: "", address: "", phone: "" };
        showModal = true;
    }
    function openEdit(b) {
        editing = b;
        form = { name: b.name, address: b.address, phone: b.phone };
        showModal = true;
    }

    async function save() {
        const data = {
            name: form.name,
            address: form.address,
            phone: form.phone,
        };
        let res;
        if (editing) {
            res = await api.put("/branches/" + editing.id, data);
        } else {
            res = await api.post("/branches", data);
        }
        if (res.success) {
            toastStore.success(
                editing ? "Cabang diperbarui" : "Cabang ditambahkan",
            );
            showModal = false;
            loadBranches();
        } else {
            toastStore.error(res.error);
        }
    }

    async function remove(id) {
        if (!confirm("Nonaktifkan cabang ini?")) return;
        const res = await api.delete("/branches/" + id);
        if (res.success) {
            toastStore.success("Cabang dinonaktifkan");
            loadBranches();
        } else {
            toastStore.error(res.error);
        }
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <h3 class="card-title">Daftar Cabang</h3>
            {#if authStore.hasPermission("branch.create")}
                <button class="btn btn-primary btn-sm" onclick={openCreate}
                    >+ Tambah Cabang</button
                >
            {/if}
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !branches.length}
            <div class="empty-state"><p>Belum ada cabang</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>Nama</th><th>Alamat</th><th>Telepon</th><th
                                >Status</th
                            ><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each branches as b}
                            <tr>
                                <td
                                    style="color:var(--text-primary);font-weight:500"
                                    >{b.name}</td
                                >
                                <td>{b.address || "-"}</td>
                                <td>{b.phone || "-"}</td>
                                <td
                                    ><span
                                        class="badge"
                                        class:badge-success={b.is_active}
                                        class:badge-danger={!b.is_active}
                                        >{b.is_active
                                            ? "Aktif"
                                            : "Nonaktif"}</span
                                    ></td
                                >
                                <td>
                                    <div style="display:flex;gap:0.5rem">
                                        {#if authStore.hasPermission("branch.update")}<button
                                                class="btn btn-secondary btn-sm"
                                                onclick={() => openEdit(b)}
                                                >Edit</button
                                            >{/if}
                                        {#if authStore.hasPermission("branch.delete")}<button
                                                class="btn btn-danger btn-sm"
                                                onclick={() => remove(b.id)}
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
                    {editing ? "Edit Cabang" : "Tambah Cabang"}
                </h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-group">
                <label class="form-label">Nama Cabang</label>
                <input
                    class="form-input"
                    bind:value={form.name}
                    placeholder="Nama cabang"
                    required
                />
            </div>
            <div class="form-group">
                <label class="form-label">Alamat</label>
                <textarea
                    class="form-textarea"
                    bind:value={form.address}
                    placeholder="Alamat lengkap"
                ></textarea>
            </div>
            <div class="form-group">
                <label class="form-label">Telepon</label>
                <input
                    class="form-input"
                    bind:value={form.phone}
                    placeholder="No. telepon"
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
