<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";

    let users = $state([]);
    let branches = $state([]);
    let roles = $state([]);
    let loading = $state(true);
    let showModal = $state(false);
    let editing = $state(null);
    let form = $state({
        username: "",
        email: "",
        password: "",
        full_name: "",
        branch_id: "",
        role_id: "",
    });

    $effect(() => {
        loadAll();
    });

    async function loadAll() {
        loading = true;
        const [uRes, bRes, rRes] = await Promise.all([
            api.get("/users"),
            api.get("/branches"),
            api.get("/roles"),
        ]);
        if (uRes.success) users = uRes.data || [];
        if (bRes.success) branches = bRes.data || [];
        if (rRes.success) roles = rRes.data || [];
        loading = false;
    }

    function openCreate() {
        editing = null;
        form = {
            username: "",
            email: "",
            password: "",
            full_name: "",
            branch_id: branches[0]?.id || "",
            role_id: roles[0]?.id || "",
        };
        showModal = true;
    }
    function openEdit(u) {
        editing = u;
        form = {
            username: u.username,
            email: u.email,
            password: "",
            full_name: u.full_name,
            branch_id: u.branch_id,
            role_id: u.role_id,
        };
        showModal = true;
    }

    async function save() {
        const data = { ...form };
        if (editing && !data.password) delete data.password;
        let res;
        if (editing) {
            res = await api.put("/users/" + editing.id, data);
        } else {
            res = await api.post("/users", data);
        }
        if (res.success) {
            toastStore.success(
                editing ? "Pengguna diperbarui" : "Pengguna ditambahkan",
            );
            showModal = false;
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }

    async function remove(id) {
        if (!confirm("Nonaktifkan pengguna ini?")) return;
        const res = await api.delete("/users/" + id);
        if (res.success) {
            toastStore.success("Pengguna dinonaktifkan");
            loadAll();
        } else {
            toastStore.error(res.error);
        }
    }
</script>

<div>
    <div class="card">
        <div class="card-header">
            <h3 class="card-title">Daftar Pengguna</h3>
            {#if authStore.hasPermission("user.create")}
                <button class="btn btn-primary btn-sm" onclick={openCreate}
                    >+ Tambah Pengguna</button
                >
            {/if}
        </div>
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !users.length}
            <div class="empty-state"><p>Belum ada pengguna</p></div>
        {:else}
            <div class="table-container">
                <table>
                    <thead
                        ><tr
                            ><th>Nama</th><th>Username</th><th>Cabang</th><th
                                >Role</th
                            ><th>Status</th><th>Aksi</th></tr
                        ></thead
                    >
                    <tbody>
                        {#each users as u}
                            <tr>
                                <td
                                    style="color:var(--text-primary);font-weight:500"
                                    >{u.full_name}{#if u.is_owner}
                                        <span class="badge badge-info"
                                            >Owner</span
                                        >{/if}</td
                                >
                                <td>{u.username}</td>
                                <td>{u.branch_name}</td>
                                <td
                                    ><span class="badge badge-default"
                                        >{u.role_name}</span
                                    ></td
                                >
                                <td
                                    ><span
                                        class="badge"
                                        class:badge-success={u.is_active}
                                        class:badge-danger={!u.is_active}
                                        >{u.is_active
                                            ? "Aktif"
                                            : "Nonaktif"}</span
                                    ></td
                                >
                                <td>
                                    {#if !u.is_owner}
                                        <div style="display:flex;gap:0.5rem">
                                            {#if authStore.hasPermission("user.update")}<button
                                                    class="btn btn-secondary btn-sm"
                                                    onclick={() => openEdit(u)}
                                                    >Edit</button
                                                >{/if}
                                            {#if authStore.hasPermission("user.delete")}<button
                                                    class="btn btn-danger btn-sm"
                                                    onclick={() => remove(u.id)}
                                                    >Hapus</button
                                                >{/if}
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
                <h3 class="modal-title">
                    {editing ? "Edit Pengguna" : "Tambah Pengguna"}
                </h3>
                <button class="modal-close" onclick={() => (showModal = false)}
                    >×</button
                >
            </div>
            <div class="form-group">
                <label class="form-label">Nama Lengkap</label>
                <input
                    class="form-input"
                    bind:value={form.full_name}
                    required
                />
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Username</label>
                    <input
                        class="form-input"
                        bind:value={form.username}
                        required
                        disabled={!!editing}
                    />
                </div>
                <div class="form-group">
                    <label class="form-label">Email</label>
                    <input
                        class="form-input"
                        type="email"
                        bind:value={form.email}
                    />
                </div>
            </div>
            <div class="form-group">
                <label class="form-label"
                    >{editing
                        ? "Password Baru (kosongkan jika tidak diubah)"
                        : "Password"}</label
                >
                <input
                    class="form-input"
                    type="password"
                    bind:value={form.password}
                    placeholder={editing
                        ? "Kosongkan jika tidak diubah"
                        : "Min. 6 karakter"}
                />
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label class="form-label">Cabang</label>
                    <select class="form-select" bind:value={form.branch_id}>
                        {#each branches as b}<option value={b.id}
                                >{b.name}</option
                            >{/each}
                    </select>
                </div>
                <div class="form-group">
                    <label class="form-label">Role</label>
                    <select class="form-select" bind:value={form.role_id}>
                        {#each roles as r}<option value={r.id}>{r.name}</option
                            >{/each}
                    </select>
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
