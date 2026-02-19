-- ============================================================
-- SEED DATA untuk POS Petshop
-- Tenant: Happy Paws Pet Shop
-- 
-- Akun yang tersedia setelah seed:
--   Owner   : owner   / owner123
--   Kasir   : kasir   / kasir123
--   Manager : manager   / manager123
-- ============================================================

DO $$
DECLARE
    v_tenant_id       UUID;
    v_branch1_id      UUID;
    v_branch2_id      UUID;
    v_role_owner_id   UUID;
    v_role_kasir_id   UUID;
    v_role_manager_id UUID;
    v_user_owner_id   UUID;
    v_user_kasir_id   UUID;
    v_user_manager_id UUID;

    v_prod_1  UUID; v_prod_2  UUID; v_prod_3  UUID; v_prod_4  UUID;
    v_prod_5  UUID; v_prod_6  UUID; v_prod_7  UUID; v_prod_8  UUID;
    v_prod_9  UUID; v_prod_10 UUID; v_prod_11 UUID; v_prod_12 UUID;

    v_tx1 UUID; v_tx2 UUID; v_tx3 UUID;
BEGIN

-- ----------------------------------------------------------------
-- 1. TENANT
-- ----------------------------------------------------------------
INSERT INTO tenants (name, email, phone)
VALUES ('Happy Paws Pet Shop', 'admin@happypaws.id', '081234567890')
RETURNING id INTO v_tenant_id;

-- ----------------------------------------------------------------
-- 2. BRANCHES
-- ----------------------------------------------------------------
INSERT INTO branches (tenant_id, name, address, phone)
VALUES (v_tenant_id, 'Cabang Utama - Bandung', 'Jl. Soekarno Hatta No.123, Bandung', '022-1234567')
RETURNING id INTO v_branch1_id;

INSERT INTO branches (tenant_id, name, address, phone)
VALUES (v_tenant_id, 'Cabang Cimahi', 'Jl. Raya Cimahi No.45, Cimahi', '022-9876543')
RETURNING id INTO v_branch2_id;

-- ----------------------------------------------------------------
-- 3. ROLES
-- ----------------------------------------------------------------
INSERT INTO roles (tenant_id, name, is_default)
VALUES (v_tenant_id, 'Owner', false)
RETURNING id INTO v_role_owner_id;

INSERT INTO roles (tenant_id, name, is_default)
VALUES (v_tenant_id, 'Kasir', true)
RETURNING id INTO v_role_kasir_id;

INSERT INTO roles (tenant_id, name, is_default)
VALUES (v_tenant_id, 'Manager', false)
RETURNING id INTO v_role_manager_id;

-- ----------------------------------------------------------------
-- 4. ROLE PERMISSIONS
-- ----------------------------------------------------------------
INSERT INTO role_permissions (role_id, permission_id, branch_id)
SELECT v_role_owner_id, id, NULL FROM permissions;

INSERT INTO role_permissions (role_id, permission_id, branch_id)
SELECT v_role_kasir_id, id, NULL FROM permissions
WHERE code IN ('transaction.create','transaction.view','product.view','inventory.view','report.sales');

INSERT INTO role_permissions (role_id, permission_id, branch_id)
SELECT v_role_manager_id, id, NULL FROM permissions
WHERE code NOT IN ('user.delete','role.delete','role.create','role.update');

-- ----------------------------------------------------------------
-- 5. USERS
-- ----------------------------------------------------------------
-- owner / owner123
INSERT INTO users (tenant_id, branch_id, role_id, username, email, password_hash, full_name, is_owner)
VALUES (v_tenant_id, v_branch1_id, v_role_owner_id, 'owner', 'owner@happypaws.id',
    '$2a$10$NlEnCVOterb7JChf.SPuq.QuGlsEDuIzBmYgJTohFMReaw5gwUFTy', 'Ahmad Fauzi', true)
RETURNING id INTO v_user_owner_id;

-- kasir / kasir123
INSERT INTO users (tenant_id, branch_id, role_id, username, email, password_hash, full_name, is_owner)
VALUES (v_tenant_id, v_branch1_id, v_role_kasir_id, 'kasir', 'kasir@happypaws.id',
    '$2b$10$n3Nw1T4au9TgyVyIPwXpe.V56q79qOOv55yDhSVQ2zdQYcStJjXq.', 'Siti Rahayu', false)
RETURNING id INTO v_user_kasir_id;

-- manager / manager123
INSERT INTO users (tenant_id, branch_id, role_id, username, email, password_hash, full_name, is_owner)
VALUES (v_tenant_id, v_branch2_id, v_role_manager_id, 'manager', 'manager@happypaws.id',
    '$2a$10$Fe6JjQ1ZCFJ0ZeaNvXsCR.Y1CjjKP0/ls95neN1PhL/z7FFLaTfXq', 'Budi Santoso', false)
RETURNING id INTO v_user_manager_id;

-- ----------------------------------------------------------------
-- 6. PRODUCTS
-- ----------------------------------------------------------------
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'MKN-001', 'Royal Canin Adult Cat 1kg', 'Makanan kucing dewasa premium', 95000, 'Makanan Kucing', 'pcs') RETURNING id INTO v_prod_1;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'MKN-002', 'Whiskas Tuna 400gr', 'Makanan kucing rasa tuna', 25000, 'Makanan Kucing', 'pcs') RETURNING id INTO v_prod_2;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'MKN-003', 'Pedigree Adult Dog 1kg', 'Makanan anjing dewasa premium', 75000, 'Makanan Anjing', 'pcs') RETURNING id INTO v_prod_3;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'MKN-004', 'Friskies Kitten 400gr', 'Makanan anak kucing', 22000, 'Makanan Kucing', 'pcs') RETURNING id INTO v_prod_4;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'VIT-001', 'Nutriplus Gel Kucing', 'Suplemen vitamin untuk kucing', 45000, 'Vitamin & Suplemen', 'pcs') RETURNING id INTO v_prod_5;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'VIT-002', 'Calcium Plus Anjing', 'Suplemen kalsium untuk anjing', 55000, 'Vitamin & Suplemen', 'pcs') RETURNING id INTO v_prod_6;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'GRM-001', 'Shampoo Kucing Anti Jamur 200ml', 'Sampo kucing formula anti jamur', 35000, 'Grooming', 'pcs') RETURNING id INTO v_prod_7;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'GRM-002', 'Sisir Bulu Stainless', 'Sisir bulu hewan peliharaan', 28000, 'Grooming', 'pcs') RETURNING id INTO v_prod_8;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'AKS-001', 'Kandang Kucing Lipat L', 'Kandang portabel untuk kucing ukuran L', 285000, 'Aksesoris', 'pcs') RETURNING id INTO v_prod_9;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'AKS-002', 'Mainan Bulu Interaktif', 'Mainan interaktif bulu untuk kucing', 18000, 'Aksesoris', 'pcs') RETURNING id INTO v_prod_10;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'PSR-001', 'Pasir Kucing Gumpal 5L', 'Pasir kucing anti bau bentonite', 42000, 'Pasir & Alas', 'pcs') RETURNING id INTO v_prod_11;
INSERT INTO products (tenant_id, sku, name, description, price, category, unit) VALUES (v_tenant_id, 'OBT-001', 'Drontal Obat Cacing Kucing', 'Obat cacing untuk kucing dewasa', 65000, 'Obat & Kesehatan', 'pcs') RETURNING id INTO v_prod_12;

-- ----------------------------------------------------------------
-- 7. INVENTORY
-- ----------------------------------------------------------------
INSERT INTO inventory (tenant_id, product_id, branch_id, stock, min_stock) VALUES
    (v_tenant_id, v_prod_1,  v_branch1_id, 50,  5),
    (v_tenant_id, v_prod_2,  v_branch1_id, 120, 10),
    (v_tenant_id, v_prod_3,  v_branch1_id, 40,  5),
    (v_tenant_id, v_prod_4,  v_branch1_id, 80,  10),
    (v_tenant_id, v_prod_5,  v_branch1_id, 30,  5),
    (v_tenant_id, v_prod_6,  v_branch1_id, 25,  5),
    (v_tenant_id, v_prod_7,  v_branch1_id, 60,  10),
    (v_tenant_id, v_prod_8,  v_branch1_id, 45,  5),
    (v_tenant_id, v_prod_9,  v_branch1_id, 15,  2),
    (v_tenant_id, v_prod_10, v_branch1_id, 90,  15),
    (v_tenant_id, v_prod_11, v_branch1_id, 70,  10),
    (v_tenant_id, v_prod_12, v_branch1_id, 20,  3);

INSERT INTO inventory (tenant_id, product_id, branch_id, stock, min_stock) VALUES
    (v_tenant_id, v_prod_1,  v_branch2_id, 30,  5),
    (v_tenant_id, v_prod_2,  v_branch2_id, 60,  10),
    (v_tenant_id, v_prod_3,  v_branch2_id, 25,  5),
    (v_tenant_id, v_prod_4,  v_branch2_id, 50,  10),
    (v_tenant_id, v_prod_5,  v_branch2_id, 15,  3),
    (v_tenant_id, v_prod_6,  v_branch2_id, 12,  3),
    (v_tenant_id, v_prod_7,  v_branch2_id, 35,  5),
    (v_tenant_id, v_prod_8,  v_branch2_id, 20,  5),
    (v_tenant_id, v_prod_9,  v_branch2_id, 8,   2),
    (v_tenant_id, v_prod_10, v_branch2_id, 40,  10),
    (v_tenant_id, v_prod_11, v_branch2_id, 35,  5),
    (v_tenant_id, v_prod_12, v_branch2_id, 10,  2);

-- ----------------------------------------------------------------
-- 8. TRANSACTIONS
-- ----------------------------------------------------------------
INSERT INTO transactions (tenant_id, branch_id, cashier_id, invoice_number, subtotal, tax, discount, total, amount_paid, change_amount, payment_method, status, is_synced)
VALUES (v_tenant_id, v_branch1_id, v_user_kasir_id, 'INV-20260201-0001', 148000, 0, 0, 148000, 150000, 2000, 'cash', 'completed', true)
RETURNING id INTO v_tx1;

INSERT INTO transaction_items (transaction_id, product_id, product_name, product_price, quantity, subtotal) VALUES
    (v_tx1, v_prod_1, 'Royal Canin Adult Cat 1kg', 95000, 1, 95000),
    (v_tx1, v_prod_2, 'Whiskas Tuna 400gr',         25000, 1, 25000),
    (v_tx1, v_prod_8, 'Sisir Bulu Stainless',        28000, 1, 28000);

INSERT INTO transactions (tenant_id, branch_id, cashier_id, invoice_number, subtotal, tax, discount, total, amount_paid, change_amount, payment_method, status, is_synced)
VALUES (v_tenant_id, v_branch1_id, v_user_kasir_id, 'INV-20260210-0002', 321000, 0, 27000, 294000, 294000, 0, 'transfer', 'completed', true)
RETURNING id INTO v_tx2;

INSERT INTO transaction_items (transaction_id, product_id, product_name, product_price, quantity, subtotal) VALUES
    (v_tx2, v_prod_9,  'Kandang Kucing Lipat L', 285000, 1, 285000),
    (v_tx2, v_prod_10, 'Mainan Bulu Interaktif',  18000,  2,  36000);

INSERT INTO transactions (tenant_id, branch_id, cashier_id, invoice_number, subtotal, tax, discount, total, amount_paid, change_amount, payment_method, status, is_synced)
VALUES (v_tenant_id, v_branch1_id, v_user_kasir_id, 'INV-20260215-0003', 122000, 0, 0, 122000, 200000, 78000, 'cash', 'completed', true)
RETURNING id INTO v_tx3;

INSERT INTO transaction_items (transaction_id, product_id, product_name, product_price, quantity, subtotal) VALUES
    (v_tx3, v_prod_5,  'Nutriplus Gel Kucing',           45000, 1, 45000),
    (v_tx3, v_prod_11, 'Pasir Kucing Gumpal 5L',         42000, 1, 42000),
    (v_tx3, v_prod_7,  'Shampoo Kucing Anti Jamur 200ml', 35000, 1, 35000);

-- ----------------------------------------------------------------
-- 9. INVENTORY TRANSFERS
-- ----------------------------------------------------------------
INSERT INTO inventory_transfers (tenant_id, from_branch_id, to_branch_id, product_id, quantity, status, requested_by, approved_by, notes)
VALUES (v_tenant_id, v_branch1_id, v_branch2_id, v_prod_1, 10, 'approved', v_user_owner_id, v_user_owner_id, 'Restock Royal Canin untuk Cabang Cimahi');

INSERT INTO inventory_transfers (tenant_id, from_branch_id, to_branch_id, product_id, quantity, status, requested_by, notes)
VALUES (v_tenant_id, v_branch2_id, v_branch1_id, v_prod_9, 3, 'pending', v_user_manager_id, 'Stok kandang berlebih di Cimahi');

END $$;
