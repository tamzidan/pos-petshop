<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let roles = $state([]);
    let allPermissions = $state([]);
    let branches = $state([]);
    let loading = $state(true);
    let showModal = $state(false);
    let showPermModal = $state(false);
    let editing = $state(null);
    let permRole = $state(null);
    let form = $state({ name: "" });
    let permSelections = $state([]);

    $effect(() => {
        loadAll();
    });

    async function loadAll() {
        loading = true;
        const [rRes, pRes, bRes] = await Promise.all([
            api.get("/roles"),
            api.get("/permissions"),
            api.get("/branches"),
        ]);
        if (rRes.success) roles = rRes.data || [];
        if (pRes.success) allPermissions = pRes.data || [];
        if (bRes.success) branches = bRes.data || [];
        loading = false;
    }

    function openCreate() {
        editing = null;
        form = { name: "" };
        showModal = true;
    }
    function openEdit(r) {
        editing = r;
        form = { name: r.name };
        showModal = true;
    }

    async function save() {
        let res;
        if (editing) {
            res = await api.put("/roles/" + editing.id, { name: form.name });
        } else {
            res = await api.post("/roles", { name: form.name });
        }
        if (res.success) {
            toastStore.success(
                editing ? "Role diperbarui" : "Role ditambahkan",
            );
            showModal = false;
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    async function remove(id) {
        if (!confirm("Hapus role ini?")) return;
        const res = await api.delete("/roles/" + id);
        if (res.success) {
            toastStore.success("Role dihapus");
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    async function openPermissions(role) {
        permRole = role;
        const res = await api.get("/roles/" + role.id);
        if (res.success) {
            const existing = res.data.permissions || [];
            permSelections = allPermissions.map((p) => ({
                permission_id: p.id,
                code: p.code,
                name: p.name,
                module: p.module,
                checked: existing.some((e) => e.permission_id === p.id),
                branch_id:
                    existing.find((e) => e.permission_id === p.id)?.branch_id ||
                    null,
            }));
        }
        showPermModal = true;
    }

    async function savePermissions() {
        const perms = permSelections
            .filter((p) => p.checked)
            .map((p) => ({
                permission_id: p.permission_id,
                branch_id: p.branch_id || null,
            }));
        const res = await api.put("/roles/" + permRole.id + "/permissions", {
            permissions: perms,
        });
        if (res.success) {
            toastStore.success("Permission diperbarui");
            showPermModal = false;
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    function getModules() {
        const mods = [...new Set(allPermissions.map((p) => p.module))];
        return mods;
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <h3 class="card-title">Daftar Role</h3>
            {#if authStore.hasPermission("role.create")}
                <button class="btn btn-primary btn-sm" onclick={openCreate}
                    >+ Tambah Role</button
                >
            {/if}
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !roles.length}
            <div class="empty-state"><p>Belum ada role</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr><th>Nama</th><th>Default</th><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each roles as r}
                            <tr>
                                <td
                                    style="color:var(--text-primary);font-weight:500"
                                    >{r.name}</td
                                >
                                <td
                                    >{#if r.is_default}<span
                                            class="badge badge-info"
                                            >Default</span
                                        >{/if}</td
                                >
                                <td>
                                    <div style="display:flex;gap:0.5rem">
                                        {#if authStore.hasPermission("role.update")}
                                            <button
                                                class="btn btn-secondary btn-sm"
                                                onclick={() =>
                                                    openPermissions(r)}
                                                >Permission</button
                                            >
                                            <button
                                                class="btn btn-secondary btn-sm"
                                                onclick={() => openEdit(r)}
                                                >Edit</button
                                            >
                                        {/if}
                                        {#if authStore.hasPermission("role.delete")}<button
                                                class="btn btn-danger btn-sm"
                                                onclick={() => remove(r.id)}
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
                    {editing ? "Edit Role" : "Tambah Role"}
                </h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-group">
                <label class="form-label">Nama Role</label>
                <input class="form-input" bind:value={form.name} required />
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

{#if showPermModal && permRole}
    <div class="modal-overlay" onclick={() => (showPermModal = false)}>
        <div
            class="modal"
            style="max-width:700px;max-height:90vh"
            onclick={(e) => e.stopPropagation()}
        >
            <div class="modal-header">
                <h3 class="modal-title">Permission — {permRole.name}</h3>
                <button
                    class="modal-close"
                    onclick={() => (showPermModal = false)}>×</button
                >
            </div>
            <div style="overflow-y:auto;max-height:60vh">
                {#each getModules() as mod}
                    <div style="margin-bottom:1.5rem">
                        <h4
                            style="text-transform:capitalize;margin-bottom:0.75rem;color:var(--text-primary)"
                        >
                            {mod}
                        </h4>
                        <div class="checkbox-grid">
                            {#each permSelections.filter((p) => p.module === mod) as perm}
                                <label class="checkbox-item">
                                    <input
                                        type="checkbox"
                                        bind:checked={perm.checked}
                                    />
                                    <span class="checkbox-label"
                                        >{perm.name}</span
                                    >
                                </label>
                            {/each}
                        </div>
                    </div>
                {/each}
            </div>
            <div class="modal-footer">
                <button
                    class="btn btn-secondary"
                    onclick={() => (showPermModal = false)}>Batal</button
                >
                <button class="btn btn-primary" onclick={savePermissions}
                    >Simpan Permission</button
                >
            </div>
        </div>
    </div>
{/if}
