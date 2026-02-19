<script>
    let deferredPrompt = $state(null);
    let showBanner = $state(false);
    let dismissed = $state(false);
    let installed = $state(false);

    $effect(() => {
        // Check if already installed (standalone mode)
        if (window.matchMedia('(display-mode: standalone)').matches || window.navigator.standalone) {
            installed = true;
            return;
        }

        window.addEventListener('beforeinstallprompt', (e) => {
            e.preventDefault();
            deferredPrompt = e;
            // Show banner after 3 seconds
            setTimeout(() => {
                if (!dismissed) showBanner = true;
            }, 3000);
        });

        window.addEventListener('appinstalled', () => {
            installed = true;
            showBanner = false;
            deferredPrompt = null;
        });
    });

    async function install() {
        if (!deferredPrompt) return;
        deferredPrompt.prompt();
        const { outcome } = await deferredPrompt.userChoice;
        deferredPrompt = null;
        showBanner = false;
        if (outcome === 'accepted') installed = true;
    }

    function dismiss() {
        showBanner = false;
        dismissed = true;
        // Don't show again for this session
    }
</script>

{#if showBanner && !installed}
    <div class="install-banner">
        <div class="install-icon">
            <svg viewBox="0 0 40 40" fill="none" width="32" height="32">
                <circle cx="20" cy="22" r="9" fill="white"/>
                <circle cx="11" cy="13" r="4" fill="white"/>
                <circle cx="29" cy="13" r="4" fill="white"/>
                <circle cx="7" cy="20" r="3.5" fill="white"/>
                <circle cx="33" cy="20" r="3.5" fill="white"/>
                <text x="20" y="26" text-anchor="middle" fill="#0a0a0a" font-size="7" font-weight="700" font-family="Inter,sans-serif">POS</text>
            </svg>
        </div>
        <div class="install-text">
            <div class="install-title">Install Aplikasi</div>
            <div class="install-desc">Tambahkan ke layar utama untuk akses cepat</div>
        </div>
        <div class="install-actions">
            <button class="install-btn" onclick={install}>Install</button>
            <button class="dismiss-btn" onclick={dismiss}>
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
                    <path d="M18 6L6 18M6 6l12 12"/>
                </svg>
            </button>
        </div>
    </div>
{/if}

<style>
    .install-banner {
        position: fixed;
        bottom: 1.25rem;
        left: 50%;
        transform: translateX(-50%);
        z-index: 9999;
        display: flex;
        align-items: center;
        gap: 0.75rem;
        background: #1a1a1a;
        border: 1px solid #333;
        border-radius: 14px;
        padding: 0.75rem 1rem;
        box-shadow: 0 8px 32px rgba(0,0,0,0.6), 0 0 0 1px rgba(255,255,255,0.05);
        min-width: 300px;
        max-width: 90vw;
        animation: slideUp 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
    }

    @keyframes slideUp {
        from { opacity: 0; transform: translateX(-50%) translateY(20px); }
        to   { opacity: 1; transform: translateX(-50%) translateY(0); }
    }

    .install-icon {
        width: 40px;
        height: 40px;
        background: #0a0a0a;
        border-radius: 10px;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        border: 1px solid #2a2a2a;
    }

    .install-text {
        flex: 1;
        min-width: 0;
    }

    .install-title {
        font-size: 0.85rem;
        font-weight: 600;
        color: #fafafa;
    }

    .install-desc {
        font-size: 0.73rem;
        color: #666;
        margin-top: 1px;
    }

    .install-actions {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-shrink: 0;
    }

    .install-btn {
        background: #ffffff;
        color: #0a0a0a;
        border: none;
        border-radius: 8px;
        padding: 0.4rem 0.9rem;
        font-size: 0.8rem;
        font-weight: 600;
        cursor: pointer;
        transition: opacity 0.2s;
    }

    .install-btn:hover { opacity: 0.85; }

    .dismiss-btn {
        background: transparent;
        border: none;
        color: #666;
        cursor: pointer;
        padding: 4px;
        display: flex;
        align-items: center;
        border-radius: 6px;
        transition: color 0.2s, background 0.2s;
    }

    .dismiss-btn:hover {
        color: #aaa;
        background: rgba(255,255,255,0.06);
    }
</style>
