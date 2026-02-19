<script>
    import { api } from "../lib/api/client.js";
    import { authStore } from "../lib/stores/auth.svelte.js";
    import { toastStore } from "../lib/stores/toast.svelte.js";
    import { formatCurrency } from "../lib/utils/format.js";

    let products = $state([]);
    let cart = $state([]);
    let loading = $state(true);
    let search = $state("");
    let discount = $state(0);
    let paymentAmount = $state(0);
    let paymentMethod = $state("cash");
    let showCheckout = $state(false);
    let processing = $state(false);

    $effect(() => {
        loadProducts();
    });

    async function loadProducts() {
        loading = true;
        const branchId = authStore.user?.branch_id;
        if (!branchId) {
            loading = false;
            return;
        }
        const q = search ? `?search=${encodeURIComponent(search)}` : "";
        const res = await api.get("/inventory/branch/" + branchId + q);
        if (res.success) products = res.data || [];
        loading = false;
    }

    function addToCart(item) {
        const existing = cart.find((c) => c.product_id === item.product_id);
        if (existing) {
            if (existing.quantity >= item.stock) {
                toastStore.warning("Stock tidak cukup");
                return;
            }
            cart = cart.map((c) =>
                c.product_id === item.product_id
                    ? { ...c, quantity: c.quantity + 1 }
                    : c,
            );
        } else {
            cart = [
                ...cart,
                {
                    product_id: item.product_id,
                    name: item.product_name,
                    price: item.product_price,
                    quantity: 1,
                    max_stock: item.stock,
                },
            ];
        }
    }

    function updateQty(productId, delta) {
        cart = cart
            .map((c) => {
                if (c.product_id !== productId) return c;
                const newQty = c.quantity + delta;
                if (newQty <= 0) return null;
                if (newQty > c.max_stock) {
                    toastStore.warning("Stock tidak cukup");
                    return c;
                }
                return { ...c, quantity: newQty };
            })
            .filter(Boolean);
    }

    function removeFromCart(productId) {
        cart = cart.filter((c) => c.product_id !== productId);
    }

    function clearCart() {
        cart = [];
        discount = 0;
        paymentAmount = 0;
    }

    $effect(() => {
        paymentAmount = totalAfterDiscount;
    });

    const subtotal = $derived(
        cart.reduce((sum, c) => sum + c.price * c.quantity, 0),
    );
    const totalAfterDiscount = $derived(Math.max(0, subtotal - discount));
    const change = $derived(Math.max(0, paymentAmount - totalAfterDiscount));

    async function checkout() {
        if (!cart.length) {
            toastStore.warning("Keranjang kosong");
            return;
        }
        if (paymentAmount < totalAfterDiscount) {
            toastStore.warning("Pembayaran kurang");
            return;
        }
        processing = true;
        const items = cart.map((c) => ({
            product_id: c.product_id,
            quantity: c.quantity,
            unit_price: c.price,
        }));
        const res = await api.post("/transactions", {
            branch_id: authStore.user.branch_id,
            items,
            discount_amount: parseFloat(discount) || 0,
            payment_method: paymentMethod,
            payment_amount: parseFloat(paymentAmount),
        });
        if (res.success) {
            toastStore.success(
                "Transaksi berhasil! No: " + (res.data.invoice_number || ""),
            );
            clearCart();
            showCheckout = false;
            loadProducts();
        } else {
            toastStore.error(res.error);
        }
        processing = false;
    }

    let searchTimeout;
    function onSearch() {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(loadProducts, 300);
    }

    const filteredProducts = $derived(products.filter((p) => p.stock > 0));
</script>

<div class="pos-layout">
    <!-- Products Grid -->
    <div class="pos-products">
        <div
            style="display:flex;gap:1rem;margin-bottom:1rem;align-items:center"
        >
            <div class="search-bar" style="flex:1;max-width:100%">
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
        {#if loading}
            <div class="loading-page"><div class="spinner"></div></div>
        {:else if !filteredProducts.length}
            <div class="empty-state"><p>Tidak ada produk tersedia</p></div>
        {:else}
            <div class="product-grid">
                {#each filteredProducts as item}
                    <div class="product-card" onclick={() => addToCart(item)}>
                        <div class="product-card-name">{item.product_name}</div>
                        <div class="product-card-price">
                            {formatCurrency(item.product_price)}
                        </div>
                        <div class="product-card-stock">
                            Stock: {item.stock}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>

    <!-- Cart -->
    <div class="pos-cart">
        <div
            class="pos-cart-header"
            style="display:flex;justify-content:space-between;align-items:center"
        >
            <span>Keranjang ({cart.length})</span>
            {#if cart.length}
                <button
                    class="btn btn-ghost btn-sm"
                    onclick={clearCart}
                    style="color:var(--danger)">Hapus Semua</button
                >
            {/if}
        </div>
        <div class="pos-cart-items">
            {#if !cart.length}
                <div class="empty-state" style="padding:2rem">
                    <p>Belum ada item</p>
                </div>
            {:else}
                {#each cart as item}
                    <div class="pos-cart-item">
                        <div style="flex:1">
                            <div
                                style="font-size:0.85rem;font-weight:500;color:var(--text-primary);margin-bottom:0.125rem"
                            >
                                {item.name}
                            </div>
                            <div
                                style="font-size:0.8rem;color:var(--text-muted)"
                            >
                                {formatCurrency(item.price)}
                            </div>
                        </div>
                        <div class="qty-control">
                            <button
                                class="qty-btn"
                                onclick={() => updateQty(item.product_id, -1)}
                                >−</button
                            >
                            <span class="qty-value">{item.quantity}</span>
                            <button
                                class="qty-btn"
                                onclick={() => updateQty(item.product_id, 1)}
                                >+</button
                            >
                        </div>
                        <div
                            style="font-weight:600;min-width:80px;text-align:right;font-size:0.85rem"
                        >
                            {formatCurrency(item.price * item.quantity)}
                        </div>
                        <button
                            class="btn btn-ghost btn-sm"
                            onclick={() => removeFromCart(item.product_id)}
                            style="color:var(--danger);padding:0.25rem"
                            >✕</button
                        >
                    </div>
                {/each}
            {/if}
        </div>
        <div class="pos-cart-footer">
            <div class="pos-summary-row">
                <span>Subtotal</span>
                <span>{formatCurrency(subtotal)}</span>
            </div>
            <div class="pos-summary-row">
                <span>Diskon</span>
                <input
                    class="form-input"
                    type="number"
                    style="width:120px;padding:0.25rem 0.5rem;text-align:right"
                    bind:value={discount}
                    min="0"
                />
            </div>
            <div class="pos-summary-row total">
                <span>Total</span>
                <span>{formatCurrency(totalAfterDiscount)}</span>
            </div>
            <button
                class="btn btn-primary btn-lg"
                style="width:100%;margin-top:1rem"
                onclick={() => (showCheckout = true)}
                disabled={!cart.length}
            >
                Bayar
            </button>
        </div>
    </div>
</div>

{#if showCheckout}
    <div class="modal-overlay" onclick={() => (showCheckout = false)}>
        <div class="modal" onclick={(e) => e.stopPropagation()}>
            <div class="modal-header">
                <h3 class="modal-title">Pembayaran</h3>
                <button
                    class="modal-close"
                    onclick={() => (showCheckout = false)}>×</button
                >
            </div>
            <div
                style="background:var(--bg-tertiary);padding:1rem;border-radius:var(--radius-sm);margin-bottom:1rem"
            >
                <div
                    class="pos-summary-row total"
                    style="border:none;padding:0;margin:0"
                >
                    <span>Total Bayar</span>
                    <span style="font-size:1.5rem"
                        >{formatCurrency(totalAfterDiscount)}</span
                    >
                </div>
            </div>
            <div class="form-group">
                <label class="form-label">Metode Pembayaran</label>
                <select class="form-select" bind:value={paymentMethod}>
                    <option value="cash">Tunai</option>
                    <option value="debit">Kartu Debit</option>
                    <option value="credit">Kartu Kredit</option>
                    <option value="transfer">Transfer</option>
                    <option value="e-wallet">E-Wallet</option>
                </select>
            </div>
            <div class="form-group">
                <label class="form-label">Jumlah Bayar</label>
                <input
                    class="form-input"
                    type="number"
                    bind:value={paymentAmount}
                    min={totalAfterDiscount}
                    style="font-size:1.1rem;font-weight:600"
                />
            </div>
            {#if paymentMethod === "cash" && paymentAmount > totalAfterDiscount}
                <div
                    style="background:rgba(74,222,128,0.1);border:1px solid rgba(74,222,128,0.3);padding:0.75rem;border-radius:var(--radius-sm);margin-bottom:1rem"
                >
                    <div
                        class="pos-summary-row"
                        style="margin:0;color:var(--success);font-weight:600"
                    >
                        <span>Kembalian</span>
                        <span style="font-size:1.25rem"
                            >{formatCurrency(change)}</span
                        >
                    </div>
                </div>
            {/if}
            <div class="modal-footer">
                <button
                    class="btn btn-secondary"
                    onclick={() => (showCheckout = false)}>Batal</button
                >
                <button
                    class="btn btn-primary"
                    onclick={checkout}
                    disabled={processing || paymentAmount < totalAfterDiscount}
                >
                    {processing ? "Memproses..." : "Konfirmasi Pembayaran"}
                </button>
            </div>
        </div>
    </div>
{/if}
