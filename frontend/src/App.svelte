<script>
  import { api, isLoggedIn, clearTokens, setTokens } from './lib/api/client.js';
  import { authStore } from './lib/stores/auth.svelte.js';
  import { toastStore } from './lib/stores/toast.svelte.js';
  import { untrack } from 'svelte';

  import Welcome from './pages/Welcome.svelte';
  import Login from './pages/Login.svelte';
  import Register from './pages/Register.svelte';
  import PWAInstallPrompt from './lib/PWAInstallPrompt.svelte';
  import Dashboard from './pages/Dashboard.svelte';
  import Branches from './pages/Branches.svelte';
  import Users from './pages/Users.svelte';
  import Roles from './pages/Roles.svelte';
  import Products from './pages/Products.svelte';
  import Inventory from './pages/Inventory.svelte';
  import Transfers from './pages/Transfers.svelte';
  import POS from './pages/POS.svelte';
  import Transactions from './pages/Transactions.svelte';
  import Reports from './pages/Reports.svelte';

  let currentPage = $state(getPageFromHash());
  let sidebarOpen = $state(false);
  let isOnline = $state(navigator.onLine);

  window.addEventListener('hashchange', () => { currentPage = getPageFromHash(); });
  window.addEventListener('online', () => { isOnline = true; toastStore.success('Kembali online'); });
  window.addEventListener('offline', () => { isOnline = false; toastStore.warning('Anda sedang offline'); });

  function getPageFromHash() {
    const hash = window.location.hash.slice(2) || 'welcome';
    return hash;
  }

  function navigate(page) {
    window.location.hash = '#/' + page;
    sidebarOpen = false;
  }

  function logout() {
    clearTokens();
    authStore.clear();
    navigate('login');
  }

  // Load user on mount — untrack currentPage agar effect tidak re-run saat pindah halaman
  $effect(() => {
    if (isLoggedIn()) {
      loadUser();
    } else {
      authStore.setLoading(false);
      const page = untrack(() => currentPage);
      if (page !== 'register' && page !== 'login' && page !== 'welcome') navigate('welcome');
    }
  });

  async function loadUser() {
    try {
      const res = await api.get('/auth/me');
      if (res.success) {
        authStore.setUser(res.data.user, res.data.permissions);
      } else {
        authStore.clear();
        navigate('login');
      }
    } catch {
      authStore.clear();
      navigate('login');
    }
  }

  const navItems = [
    { section: 'Menu Utama', items: [
      { page: 'dashboard', label: 'Dashboard', icon: 'grid', perm: null },
      { page: 'pos', label: 'POS / Kasir', icon: 'shopping-cart', perm: 'transaction.create' },
    ]},
    { section: 'Kelola', items: [
      { page: 'branches', label: 'Cabang', icon: 'map-pin', perm: 'branch.view' },
      { page: 'products', label: 'Produk', icon: 'package', perm: 'product.view' },
      { page: 'inventory', label: 'Inventori', icon: 'layers', perm: 'inventory.view' },
      { page: 'transfers', label: 'Transfer', icon: 'repeat', perm: 'inventory.view' },
    ]},
    { section: 'Transaksi', items: [
      { page: 'transactions', label: 'Riwayat Transaksi', icon: 'file-text', perm: 'transaction.view' },
      { page: 'reports', label: 'Laporan', icon: 'bar-chart-2', perm: 'report.sales' },
    ]},
    { section: 'Pengaturan', items: [
      { page: 'users', label: 'Pengguna', icon: 'users', perm: 'user.view' },
      { page: 'roles', label: 'Role & Izin', icon: 'shield', perm: 'role.view' },
    ]},
  ];

  function canSee(perm) {
    if (!perm) return true;
    return authStore.hasPermission(perm);
  }

  const iconPaths = {
    'grid': 'M3 3h7v7H3zM14 3h7v7h-7zM14 14h7v7h-7zM3 14h7v7H3z',
    'shopping-cart': 'M9 22a1 1 0 100-2 1 1 0 000 2zm11 0a1 1 0 100-2 1 1 0 000 2zM1 1h4l2.68 13.39a2 2 0 002 1.61h9.72a2 2 0 002-1.61L23 6H6',
    'map-pin': 'M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0118 0z M12 13a3 3 0 100-6 3 3 0 000 6z',
    'package': 'M16.5 9.4l-9-5.19M21 16V8a2 2 0 00-1-1.73l-7-4a2 2 0 00-2 0l-7 4A2 2 0 003 8v8a2 2 0 001 1.73l7 4a2 2 0 002 0l7-4A2 2 0 0021 16z M3.27 6.96L12 12.01l8.73-5.05M12 22.08V12',
    'layers': 'M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5',
    'repeat': 'M17 1l4 4-4 4M3 11V9a4 4 0 014-4h14M7 23l-4-4 4-4M21 13v2a4 4 0 01-4 4H3',
    'file-text': 'M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z M14 2v6h6M16 13H8M16 17H8M10 9H8',
    'bar-chart-2': 'M18 20V10M12 20V4M6 20v-6',
    'users': 'M17 21v-2a4 4 0 00-4-4H5a4 4 0 00-4 4v2M23 21v-2a4 4 0 00-3-3.87M16 3.13a4 4 0 010 7.75 M9 11a4 4 0 100-8 4 4 0 000 8z',
    'shield': 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z',
  };
</script>

<!-- Toast notifications -->
<div class="toast-container">
  {#each toastStore.toasts as toast}
    <div class="toast toast-{toast.type}">{toast.message}</div>
  {/each}
</div>

<!-- PWA Install Banner (always present) -->
<PWAInstallPrompt />

{#if authStore.isLoading}
  <div class="auth-page">
    <div class="spinner" style="width:40px;height:40px;border-width:3px"></div>
  </div>
{:else if currentPage === 'welcome'}
  <Welcome {navigate} />
{:else if currentPage === 'login'}
  <Login {navigate} />
{:else if currentPage === 'register'}
  <Register {navigate} />
{:else if authStore.isAuthenticated}
  <!-- Offline banner -->
  {#if !isOnline}
    <div class="offline-banner">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 1l22 22M16.72 11.06A10.94 10.94 0 0119 12.55M5 12.55a10.94 10.94 0 015.17-2.39M10.71 5.05A16 16 0 0122.56 9M1.42 9a15.91 15.91 0 014.7-2.88M8.53 16.11a6 6 0 016.95 0M12 20h.01"/></svg>
      Mode Offline — Data akan disinkronkan saat online
    </div>
  {/if}

  <div class="app-layout">
    <!-- Sidebar -->
    <aside class="sidebar" class:open={sidebarOpen}>
      <div class="sidebar-logo">
        <h1>POS</h1>
        <span>Petshop System</span>
      </div>
      <nav class="sidebar-nav">
        {#each navItems as section}
          {#if section.items.some(i => canSee(i.perm))}
            <div class="nav-section">
              <div class="nav-section-title">{section.section}</div>
              {#each section.items as item}
                {#if canSee(item.perm)}
                  <button
                    class="nav-item"
                    class:active={currentPage === item.page}
                    onclick={() => navigate(item.page)}
                  >
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      <path d={iconPaths[item.icon] || ''}/>
                    </svg>
                    {item.label}
                  </button>
                {/if}
              {/each}
            </div>
          {/if}
        {/each}
      </nav>
      <div style="padding: 1rem 1.5rem; border-top: 1px solid var(--border-color);">
        <div style="font-size:0.8rem;color:var(--text-secondary);margin-bottom:0.25rem">{authStore.user?.full_name}</div>
        <div style="font-size:0.7rem;color:var(--text-muted);margin-bottom:0.75rem">{authStore.user?.role_name} — {authStore.user?.branch_name}</div>
        <div class="sync-indicator" style="margin-bottom:0.75rem">
          <span class="sync-dot" class:offline={!isOnline}></span>
          {isOnline ? 'Online' : 'Offline'}
        </div>
        <button class="btn btn-secondary btn-sm" style="width:100%" onclick={logout}>Keluar</button>
      </div>
    </aside>

    <!-- Main content -->
    <main class="main-content">
      <header class="topbar">
        <div class="topbar-left">
          <button class="btn btn-ghost btn-icon" onclick={() => sidebarOpen = !sidebarOpen} style="display:none;">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 12h18M3 6h18M3 18h18"/></svg>
          </button>
          <h2 style="font-size:1rem">{navItems.flatMap(s=>s.items).find(i=>i.page===currentPage)?.label || 'Dashboard'}</h2>
        </div>
        <div class="topbar-right">
          <div class="sync-indicator">
            <span class="sync-dot" class:offline={!isOnline}></span>
            {isOnline ? 'Terhubung' : 'Offline'}
          </div>
        </div>
      </header>

      <div class="page-content">
        {#if currentPage === 'dashboard'}
          <Dashboard />
        {:else if currentPage === 'pos'}
          <POS />
        {:else if currentPage === 'branches'}
          <Branches />
        {:else if currentPage === 'products'}
          <Products />
        {:else if currentPage === 'inventory'}
          <Inventory />
        {:else if currentPage === 'transfers'}
          <Transfers />
        {:else if currentPage === 'transactions'}
          <Transactions />
        {:else if currentPage === 'reports'}
          <Reports />
        {:else if currentPage === 'users'}
          <Users />
        {:else if currentPage === 'roles'}
          <Roles />
        {:else}
          <Dashboard />
        {/if}
      </div>
    </main>
  </div>
{:else}
  <Login {navigate} />
{/if}

<style>
  @media (max-width: 768px) {
    .topbar-left button[style*="display:none"] { display: flex !important; }
  }
</style>
