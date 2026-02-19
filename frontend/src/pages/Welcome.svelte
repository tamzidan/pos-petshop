<script>
    let { navigate } = $props();

    let visible = $state(false);

    $effect(() => {
        // Trigger animation after mount
        setTimeout(() => { visible = true; }, 50);
    });

    const features = [
        { icon: 'M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z', label: 'Multi Cabang', desc: 'Kelola beberapa cabang dalam satu sistem' },
        { icon: 'M3 3h7v7H3zM14 3h7v7h-7zM14 14h7v7h-7zM3 14h7v7H3z', label: 'Real-time POS', desc: 'Kasir cepat dengan antarmuka intuitif' },
        { icon: 'M1 1l22 22M16.72 11.06A10.94 10.94 0 0119 12.55M5 12.55a10.94 10.94 0 015.17-2.39', label: 'Mode Offline', desc: 'Tetap beroperasi tanpa internet' },
        { icon: 'M18 20V10M12 20V4M6 20v-6', label: 'Laporan Lengkap', desc: 'Analitik penjualan yang detail' },
    ];
</script>

<div class="welcome-page" class:visible>
    <!-- Animated background grid -->
    <div class="bg-grid"></div>
    <div class="bg-glow"></div>

    <div class="welcome-container">
        <!-- Logo & Hero -->
        <div class="hero-section">
            <div class="logo-badge">
                <div class="paw-icon">
                    <svg viewBox="0 0 40 40" fill="none">
                        <!-- Paw print SVG -->
                        <circle cx="20" cy="22" r="9" fill="white"/>
                        <circle cx="11" cy="13" r="4" fill="white"/>
                        <circle cx="29" cy="13" r="4" fill="white"/>
                        <circle cx="7" cy="20" r="3.5" fill="white"/>
                        <circle cx="33" cy="20" r="3.5" fill="white"/>
                        <!-- POS text -->
                        <text x="20" y="26" text-anchor="middle" fill="#0a0a0a" font-size="7" font-weight="700" font-family="Inter,sans-serif">POS</text>
                    </svg>
                </div>
                <span class="badge-label">Petshop System</span>
            </div>

            <div class="hero-text">
                <h1 class="hero-title">
                    Sistem POS<br/>
                    <span class="gradient-text">Petshop Modern</span>
                </h1>
                <p class="hero-subtitle">
                    Kelola bisnis petshop Anda dengan mudah — dari kasir, inventori,
                    hingga laporan, semua dalam satu platform.
                </p>
            </div>

            <div class="cta-group">
                <button class="btn-cta-primary" onclick={() => navigate('login')}>
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="18" height="18">
                        <path d="M15 3h4a2 2 0 012 2v14a2 2 0 01-2 2h-4M10 17l5-5-5-5M15 12H3"/>
                    </svg>
                    Masuk Sekarang
                </button>
                <button class="btn-cta-secondary" onclick={() => navigate('register')}>
                    Daftar Akun Baru
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
                        <path d="M5 12h14M12 5l7 7-7 7"/>
                    </svg>
                </button>
            </div>
        </div>

        <!-- Divider -->
        <div class="divider">
            <span>Fitur Unggulan</span>
        </div>

        <!-- Features grid -->
        <div class="features-grid">
            {#each features as feat, i}
                <div class="feature-card" style="animation-delay: {i * 80}ms">
                    <div class="feature-icon">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" width="22" height="22">
                            <path d={feat.icon}/>
                        </svg>
                    </div>
                    <div class="feature-content">
                        <div class="feature-label">{feat.label}</div>
                        <div class="feature-desc">{feat.desc}</div>
                    </div>
                </div>
            {/each}
        </div>

        <!-- Footer note -->
        <p class="welcome-footer">
            © 2025 POS Petshop · Dapat diinstall sebagai aplikasi di perangkat Anda
        </p>
    </div>
</div>

<style>
    .welcome-page {
        min-height: 100vh;
        background: var(--bg-primary);
        display: flex;
        align-items: center;
        justify-content: center;
        position: relative;
        overflow: hidden;
        opacity: 0;
        transform: translateY(12px);
        transition: opacity 0.5s ease, transform 0.5s ease;
    }

    .welcome-page.visible {
        opacity: 1;
        transform: translateY(0);
    }

    /* Background decorations */
    .bg-grid {
        position: absolute;
        inset: 0;
        background-image:
            linear-gradient(rgba(255,255,255,0.03) 1px, transparent 1px),
            linear-gradient(90deg, rgba(255,255,255,0.03) 1px, transparent 1px);
        background-size: 40px 40px;
        pointer-events: none;
    }

    .bg-glow {
        position: absolute;
        top: -200px;
        left: 50%;
        transform: translateX(-50%);
        width: 600px;
        height: 600px;
        background: radial-gradient(circle, rgba(255,255,255,0.04) 0%, transparent 70%);
        pointer-events: none;
    }

    .welcome-container {
        position: relative;
        z-index: 1;
        width: 100%;
        max-width: 520px;
        padding: 2rem 1.5rem 3rem;
        display: flex;
        flex-direction: column;
        gap: 2rem;
    }

    /* Hero */
    .hero-section {
        text-align: center;
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 1.5rem;
    }

    .logo-badge {
        display: inline-flex;
        align-items: center;
        gap: 0.6rem;
        background: var(--bg-secondary);
        border: 1px solid var(--border-color);
        padding: 0.5rem 1rem 0.5rem 0.5rem;
        border-radius: 100px;
    }

    .paw-icon {
        width: 36px;
        height: 36px;
        background: var(--bg-primary);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 4px;
    }

    .paw-icon svg {
        width: 100%;
        height: 100%;
    }

    .badge-label {
        font-size: 0.8rem;
        font-weight: 500;
        color: var(--text-secondary);
        letter-spacing: 0.02em;
    }

    .hero-title {
        font-size: clamp(1.8rem, 5vw, 2.5rem);
        font-weight: 700;
        line-height: 1.2;
        letter-spacing: -0.03em;
        color: var(--text-primary);
        margin: 0;
    }

    .gradient-text {
        background: linear-gradient(135deg, #ffffff 0%, #888888 100%);
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        background-clip: text;
    }

    .hero-subtitle {
        font-size: 0.95rem;
        color: var(--text-secondary);
        line-height: 1.65;
        max-width: 380px;
        margin: 0 auto;
    }

    /* CTA Buttons */
    .cta-group {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        width: 100%;
        max-width: 300px;
    }

    .btn-cta-primary {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.5rem;
        width: 100%;
        padding: 0.85rem 1.5rem;
        background: var(--accent);
        color: var(--bg-primary);
        border: none;
        border-radius: var(--radius-md);
        font-size: 0.9rem;
        font-weight: 600;
        cursor: pointer;
        transition: var(--transition);
        letter-spacing: 0.01em;
    }

    .btn-cta-primary:hover {
        opacity: 0.9;
        transform: translateY(-1px);
        box-shadow: 0 8px 20px rgba(255,255,255,0.15);
    }

    .btn-cta-primary:active { transform: translateY(0); }

    .btn-cta-secondary {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.4rem;
        width: 100%;
        padding: 0.85rem 1.5rem;
        background: transparent;
        color: var(--text-secondary);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-md);
        font-size: 0.875rem;
        font-weight: 500;
        cursor: pointer;
        transition: var(--transition);
    }

    .btn-cta-secondary:hover {
        border-color: var(--border-light);
        color: var(--text-primary);
        background: var(--bg-hover);
    }

    /* Divider */
    .divider {
        display: flex;
        align-items: center;
        gap: 1rem;
        color: var(--text-muted);
        font-size: 0.75rem;
        letter-spacing: 0.08em;
        text-transform: uppercase;
    }

    .divider::before,
    .divider::after {
        content: '';
        flex: 1;
        height: 1px;
        background: var(--border-color);
    }

    /* Features */
    .features-grid {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 0.75rem;
    }

    .feature-card {
        display: flex;
        align-items: flex-start;
        gap: 0.75rem;
        padding: 1rem;
        background: var(--bg-secondary);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-md);
        opacity: 0;
        transform: translateY(8px);
        animation: fadeUp 0.4s ease forwards;
        transition: border-color 0.2s ease, background 0.2s ease;
    }

    .welcome-page.visible .feature-card {
        /* ensure animation triggers when visible */
    }

    .feature-card:hover {
        border-color: var(--border-light);
        background: var(--bg-tertiary);
    }

    @keyframes fadeUp {
        to { opacity: 1; transform: translateY(0); }
    }

    .feature-icon {
        width: 36px;
        height: 36px;
        background: var(--bg-tertiary);
        border: 1px solid var(--border-color);
        border-radius: var(--radius-sm);
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        color: var(--text-primary);
    }

    .feature-label {
        font-size: 0.82rem;
        font-weight: 600;
        color: var(--text-primary);
        margin-bottom: 0.2rem;
    }

    .feature-desc {
        font-size: 0.75rem;
        color: var(--text-muted);
        line-height: 1.4;
    }

    .welcome-footer {
        text-align: center;
        font-size: 0.72rem;
        color: var(--text-muted);
    }

    /* Mobile */
    @media (max-width: 480px) {
        .features-grid { grid-template-columns: 1fr; }
        .cta-group { max-width: 100%; }
    }
</style>
