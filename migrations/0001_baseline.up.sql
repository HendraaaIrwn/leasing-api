-- 0001 baseline up
CREATE SCHEMA account;
CREATE SCHEMA mst;
CREATE SCHEMA dealer;
CREATE SCHEMA leasing;
CREATE SCHEMA finance;


SET search_path TO account;
SET search_path TO mst;
SET search_path TO dealer;
SET search_path TO leasing;
SET search_path TO finance;
-- Schema: account (autentikasi & authorization)

DROP TABLE IF EXISTS account.users CASCADE;
DROP TABLE IF EXISTS account.oauth_providers CASCADE;
DROP TABLE IF EXISTS account.user_oauth_provider CASCADE;
DROP TABLE IF EXISTS account.roles CASCADE;
DROP TABLE IF EXISTS account.user_roles CASCADE;
DROP TABLE IF EXISTS account.permissions CASCADE;
DROP TABLE IF EXISTS account.role_permission CASCADE;


-- 1. Tabel utama: users <<account>>
CREATE TABLE account.users (
    user_id         BIGSERIAL PRIMARY KEY,
    username        VARCHAR(50) UNIQUE,
    phone_number    VARCHAR(15) UNIQUE NOT NULL, -- utama untuk login OTP/PIN
    email           VARCHAR(100) UNIQUE,
    full_name       VARCHAR(100) NOT NULL,
    password        VARCHAR(255),-- hashed password
    pin_key         VARCHAR(255),-- hashed 6-digit PIN
    is_active       BOOLEAN DEFAULT TRUE,
    last_login      TIMESTAMPTZ,
    failed_attempts SMALLINT DEFAULT 0,
    locked_until    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 2. oauth_providers <<account>>
CREATE TABLE account.oauth_providers (
    provider_id     BIGSERIAL PRIMARY KEY,
    provider_name   VARCHAR(50) NOT NULL UNIQUE,-- google|apple|facebook|keycloak
    client_id       VARCHAR(255) NOT NULL,
    client_secret   VARCHAR(255) NOT NULL,-- ENCRYPT di app level!
    redirect_uri    VARCHAR(255) NOT NULL,
    issuer_url      VARCHAR(255),
    active          BOOLEAN DEFAULT TRUE,
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 3. user_oauth_provider <<account>>
CREATE TABLE account.user_oauth_provider (
    user_oauth_id   BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES account.users(user_id) ON DELETE CASCADE,
    provider_id     BIGINT NOT NULL REFERENCES account.oauth_providers(provider_id) ON DELETE RESTRICT,
    access_token    TEXT,
    refresh_token   TEXT,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, provider_id)
);

-- 4. roles <<account>>
CREATE TABLE account.roles (
    role_id         BIGSERIAL PRIMARY KEY,
    role_name       VARCHAR(50) NOT NULL UNIQUE,-- ADMIN|SALES|SURVEYOR|COLLECTION|FINANCE|CUSTOMER|SYSTEM
    description     TEXT,
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 5. user_roles <<account>>
CREATE TABLE account.user_roles (
    user_role_id    BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES account.users(user_id) ON DELETE CASCADE,
    role_id         BIGINT NOT NULL REFERENCES account.roles(role_id) ON DELETE RESTRICT,
    assigned_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    assigned_by     BIGINT REFERENCES account.users(user_id),-- admin yang assign untuk roles
    UNIQUE (user_id, role_id)
);

-- 6. permissions
CREATE TABLE account.permissions (
    permission_id   BIGSERIAL PRIMARY KEY,
    permission_type VARCHAR(100) NOT NULL UNIQUE,-- view_contract|approve_survey|dll
    description     TEXT,
    created_at      TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 7. role_permission
CREATE TABLE account.role_permission (
    role_permission_id BIGSERIAL PRIMARY KEY,
    role_id            BIGINT NOT NULL REFERENCES account.roles(role_id) ON DELETE CASCADE,
    permission_id      BIGINT NOT NULL REFERENCES account.permissions(permission_id) ON DELETE CASCADE,
    UNIQUE (role_id, permission_id)
);

-- =============================================
-- CREAETE INDEX untuk performa (login, query role, oauth)
-- =============================================
CREATE INDEX idx_users_phone_login    ON account.users(phone_number) WHERE is_active = TRUE;
CREATE INDEX idx_users_email          ON account.users(email);
CREATE INDEX idx_user_oauth_user      ON account.user_oauth_provider(user_id);
CREATE INDEX idx_user_oauth_provider  ON account.user_oauth_provider(provider_id);
CREATE INDEX idx_user_roles_user      ON account.user_roles(user_id);
CREATE INDEX idx_role_permission_role ON account.role_permission(role_id);



-- Schema: mst 

DROP TABLE IF EXISTS mst.province CASCADE;
DROP TABLE IF EXISTS mst.kabupaten CASCADE;
DROP TABLE IF EXISTS mst.kecamatan CASCADE;
DROP TABLE IF EXISTS mst.kelurahan CASCADE;
DROP TABLE IF EXISTS mst.locations CASCADE;

-- Fokus Provinsi: Jawa Barat saja
-- 1. province <<mst>>
CREATE TABLE mst.province (
    prov_id    BIGSERIAL PRIMARY KEY,
    prov_name  VARCHAR(85) UNIQUE NOT NULL
);

-- 2. kabupaten <<mst>>
CREATE TABLE mst.kabupaten (
    kab_id     BIGSERIAL PRIMARY KEY,
    kab_name   VARCHAR(85) NOT NULL,
    prov_id    BIGINT NOT NULL REFERENCES mst.province(prov_id) ON DELETE RESTRICT
);

-- 3. kecamatan <<mst>>
CREATE TABLE mst.kecamatan (
    kec_id     BIGSERIAL PRIMARY KEY,
    kec_name   VARCHAR(85) NOT NULL,
    kab_id     BIGINT NOT NULL REFERENCES mst.kabupaten(kab_id) ON DELETE RESTRICT
);

-- 4. kelurahan <<mst>>
CREATE TABLE mst.kelurahan (
    kel_id     BIGSERIAL PRIMARY KEY,
    kel_name   VARCHAR(85) NOT NULL,
    kec_id     BIGINT NOT NULL REFERENCES mst.kecamatan(kec_id) ON DELETE RESTRICT
);

-- 5. locations <<mst>>
CREATE TABLE mst.locations (
    location_id    BIGSERIAL PRIMARY KEY,
    street_address TEXT,
    postal_code    VARCHAR(10),
    longitude      numeric(9,6),
    latitude       numeric(9,6),
    kel_id         BIGINT REFERENCES mst.kelurahan(kel_id) ON DELETE SET NULL
);

-- =============================================
-- INDEX untuk performa query 
-- =============================================
CREATE INDEX idx_kabupaten_prov ON mst.kabupaten(prov_id);
CREATE INDEX idx_kecamatan_kab  ON mst.kecamatan(kab_id);
CREATE INDEX idx_kelurahan_kec  ON mst.kelurahan(kec_id);
CREATE INDEX idx_locations_kel  ON mst.locations(kel_id);

-- =============================================
-- Seed Data (INSERT raw data)
-- =============================================

-- 1. province: hanya Jawa Barat
INSERT INTO mst.province (prov_name) VALUES ('Jawa Barat');

-- 2. kabupaten: semua kab/kota di Jawa Barat 
INSERT INTO mst.kabupaten (kab_name, prov_id) VALUES
('Kabupaten Bandung', 1),
('Kabupaten Bandung Barat', 1),
('Kabupaten Bekasi', 1),
('Kabupaten Bogor', 1),
('Kabupaten Ciamis', 1),
('Kabupaten Cianjur', 1),
('Kabupaten Cirebon', 1),
('Kabupaten Garut', 1),
('Kabupaten Indramayu', 1),
('Kabupaten Karawang', 1),
('Kabupaten Kuningan', 1),
('Kabupaten Majalengka', 1),
('Kabupaten Pangandaran', 1),
('Kabupaten Purwakarta', 1),
('Kabupaten Subang', 1),
('Kabupaten Sukabumi', 1),
('Kabupaten Sumedang', 1),
('Kabupaten Tasikmalaya', 1),
('Kota Bandung', 1),
('Kota Bekasi', 1),
('Kota Bogor', 1),
('Kota Cimahi', 1),
('Kota Cirebon', 1),
('Kota Depok', 1),
('Kota Sukabumi', 1),
('Kota Tasikmalaya', 1),
('Kota Banjar', 1);

-- 3. kecamatan: contoh 5 kecamatan di Kota Bandung (kab_id asumsi 19 = Kota Bandung)
INSERT INTO mst.kecamatan (kec_name, kab_id) VALUES
('Andir', (SELECT kab_id FROM mst.kabupaten WHERE kab_name = 'Kota Bandung')),
('Antapani', (SELECT kab_id FROM mst.kabupaten WHERE kab_name = 'Kota Bandung')),
('Arcamanik', (SELECT kab_id FROM mst.kabupaten WHERE kab_name = 'Kota Bandung')),
('Astanaanyar', (SELECT kab_id FROM mst.kabupaten WHERE kab_name = 'Kota Bandung')),
('Bandung Kulon', (SELECT kab_id FROM mst.kabupaten WHERE kab_name = 'Kota Bandung'));

-- 4. kelurahan: contoh kelurahan di Kecamatan Bandung Kulon 
INSERT INTO mst.kelurahan (kel_name, kec_id) VALUES
('Caringin', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Cibuntu', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Cijerah', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Gempolsari', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Cigondewah Kaler', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Cigondewah Kidul', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Warung Muncang', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon')),
('Cigondewah Rahayu', (SELECT kec_id FROM mst.kecamatan WHERE kec_name = 'Bandung Kulon'));

-- 5. locations: alamat dummy di Bandung
INSERT INTO mst.locations (street_address, postal_code, longitude, latitude, kel_id) VALUES
('Jl. Soekarno Hatta No. 123, Caringin', '40212', '107.612345', '-6.912345', (SELECT kel_id FROM mst.kelurahan WHERE kel_name = 'Caringin')),
('Jl. Terusan Buahbatu No. 45, Cijerah', '40213', '107.598765', '-6.923456', (SELECT kel_id FROM mst.kelurahan WHERE kel_name = 'Cijerah')),
('Komplek Griya Bandung Indah, Warung Muncang', '40211', '107.585678', '-6.935678', (SELECT kel_id FROM mst.kelurahan WHERE kel_name = 'Warung Muncang'));
-- Schema: dealer

-- drop table 
DROP TABLE IF EXISTS dealer.customers CASCADE;
DROP TABLE IF EXISTS dealer.motor_types CASCADE;
DROP TABLE IF EXISTS dealer.motors CASCADE;
DROP TABLE IF EXISTS dealer.motor_assets CASCADE;

-- 1. customers kita masukan di schema dealer 
CREATE TABLE dealer.customers (
    customer_id      BIGSERIAL PRIMARY KEY,
    nik            VARCHAR(16) UNIQUE NOT NULL,
    nama_lengkap   VARCHAR(100) NOT NULL,
    tanggal_lahir  DATE,
    no_hp          VARCHAR(15) UNIQUE NOT NULL,
    email          VARCHAR(100) UNIQUE,
    pekerjaan      VARCHAR(80),
    perusahaan     VARCHAR(120),
    salary         NUMERIC(15,2),
    location_id    BIGINT REFERENCES mst.locations(location_id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 2. motor_types <<dealer>> (kategori besar: Classic, Sport, Matic, dll)
CREATE TABLE dealer.motor_types (
    moty_id    BIGSERIAL PRIMARY KEY,
    moty_name  VARCHAR(55) UNIQUE NOT NULL  -- Classic, Sport, Matic, Bebek, Maxi, dll
);

-- 3. motors <<dealer>> (stok unit motor, fokus Honda saja)
-- tuk nambahin value di motor_type -> ALTER TYPE motor_type_enum ADD VALUE 'Bebek';
CREATE TABLE dealer.motors (
    motor_id       BIGSERIAL PRIMARY KEY,
    merk           VARCHAR(50) DEFAULT 'Honda' NOT NULL,
    motor_type     VARCHAR(15) CHECK (motor_type IN ('Classic', 'Sport', 'Matic','Maxi','Bebek')),  
    tahun          SMALLINT NOT NULL,
    warna          VARCHAR(30),
    nomor_rangka   VARCHAR(30) UNIQUE NOT NULL,
    nomor_mesin    VARCHAR(30) UNIQUE NOT NULL,
    cc_mesin       VARCHAR(30),  -- misal '109.5 cc', '156.9 cc'
    nomor_polisi   VARCHAR(12) UNIQUE,
    status_unit    VARCHAR(20) DEFAULT 'ready' 
                   CHECK (status_unit IN ('ready', 'booked', 'leased', 'returned', 'repo')),
    harga_otr      NUMERIC(15,2) NOT NULL,  -- OTR Bandung 2026
    motor_moty_id  BIGINT NOT NULL REFERENCES dealer.motor_types(moty_id) ON DELETE RESTRICT,
    created_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 4. motor_assets <<dealer>> (foto, dokumen unit motor)
CREATE TABLE dealer.motor_assets (
    moas_id        BIGSERIAL PRIMARY KEY,
    file_name      VARCHAR(125) NOT NULL,
    file_size      DOUBLE PRECISION,  -- dalam bytes
    file_type      VARCHAR(15) CHECK (file_type IN ('png','jpg','jpeg','pdf','doc','docx')), 
    file_url       VARCHAR(255) NOT NULL,  -- path atau URL ke S3 atau local
    moas_motor_id  BIGINT NOT NULL REFERENCES dealer.motors(motor_id) ON DELETE CASCADE,
    created_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Index untuk performa query & searching
CREATE INDEX idx_motors_merk_type    ON dealer.motors(merk, motor_type);
CREATE INDEX idx_motors_status       ON dealer.motors(status_unit);
CREATE INDEX idx_motors_moty_id      ON dealer.motors(motor_moty_id);
CREATE INDEX idx_motor_assets_motor  ON dealer.motor_assets(moas_motor_id);
CREATE INDEX idx_customers_location  ON dealer.customers(location_id);
-- Schema: leasing (produk, kontrak, task implementasi, dokumen)
-- Schema: payment (jadwal & pembayaran)

DROP TABLE IF EXISTS leasing.leasing_product CASCADE;
DROP TABLE IF EXISTS leasing.leasing_contract CASCADE;
DROP TABLE IF EXISTS leasing.leasing_tasks CASCADE;
DROP TABLE IF EXISTS leasing.leasing_tasks_attributes CASCADE;
DROP TABLE IF EXISTS leasing.leasing_contract_documents CASCADE;
DROP TABLE IF EXISTS finance.payments CASCADE;
DROP TABLE IF EXISTS finance.payment_schedule CASCADE;


-- 1. leasing_product <<leasing>>
CREATE TABLE leasing.leasing_product (
    product_id     BIGSERIAL PRIMARY KEY,
    kode_produk    VARCHAR(20) UNIQUE NOT NULL,
    nama_produk    VARCHAR(100) NOT NULL,               -- "Bebas 1 Tahun", "DP Ringan", dll
    tenor_bulan    SMALLINT NOT NULL CHECK (tenor_bulan BETWEEN 12 AND 60),
    dp_persen_min  NUMERIC(5,2) NOT NULL,
    dp_persen_max  NUMERIC(5,2) NOT NULL,
    bunga_flat     NUMERIC(5,2) NOT NULL,                -- % flat per tahun
    admin_fee      NUMERIC(12,2) DEFAULT 0,
    asuransi       BOOLEAN DEFAULT TRUE,
    created_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 2. leasing_contract <<leasing>>
CREATE TABLE leasing.leasing_contract (
    contract_id         BIGSERIAL PRIMARY KEY,
    contract_number     VARCHAR(30) UNIQUE,
    request_date        DATE NOT NULL DEFAULT CURRENT_DATE,
    tanggal_akad        DATE,
    tanggal_mulai_cicil DATE,
    tenor_bulan         SMALLINT NOT NULL,
    nilai_kendaraan     NUMERIC(15,2) NOT NULL,
    dp_dibayar          NUMERIC(15,2) NOT NULL,
    pokok_pinjaman      NUMERIC(15,2) NOT NULL,
    total_pinjaman      NUMERIC(15,2) NOT NULL,         -- pokok + margin/bunga
    cicilan_per_bulan   NUMERIC(15,2) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'draft'
                        CHECK (status IN ('draft', 'approved', 'active', 'late', 'paid_off', 'repo', 'canceled')),
    created_at          TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    customer_id         BIGINT NOT NULL REFERENCES dealer.customers(customer_id) ON DELETE RESTRICT,  -- nasabah
    motor_id            BIGINT NOT NULL REFERENCES dealer.motors(motor_id) ON DELETE RESTRICT,
    product_id          BIGINT NOT NULL REFERENCES leasing.leasing_product(product_id) ON DELETE RESTRICT
);

-- 3. leasing_tasks <<leasing>> (implementasi task dari template)
CREATE TABLE leasing.leasing_tasks (
    task_id            BIGSERIAL PRIMARY KEY,
    task_name          VARCHAR(85) NOT NULL,
    startdate          DATE,
    enddate            DATE,
    actual_startdate   DATE,
    actual_enddate     DATE,
    status             VARCHAR(15) DEFAULT 'inprogress'
                       CHECK (status IN ('inprogress', 'completed', 'cancelled')),
    contract_id        BIGINT NOT NULL REFERENCES leasing.leasing_contract(contract_id) ON DELETE CASCADE,
    role_id            BIGINT NOT NULL REFERENCES account.roles(role_id) ON DELETE RESTRICT,
    created_at         TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    sequence_no SMALLINT DEFAULT 0  ,
    call_function TEXT DEFAULT NULL
);

-- 4. leasing_tasks_attributes <<leasing>>
CREATE TABLE leasing.leasing_tasks_attributes (
    tasa_id       BIGSERIAL PRIMARY KEY,
    tasa_name     VARCHAR(55) NOT NULL,
    tasa_value    VARCHAR(255),                            -- nilai atribut (bisa JSON/text)
    tasa_status   VARCHAR(15) DEFAULT 'inprogress'
                  CHECK (tasa_status IN ('inprogress', 'pending', 'completed', 'cancelled')),
    tasa_task_id  BIGINT NOT NULL REFERENCES leasing.leasing_tasks(task_id) ON DELETE CASCADE,  -- tasa_task_id = task_id
    created_at    TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 5. payment_schedule <<payment>>
CREATE TABLE finance.payment_schedule (
    schedule_id        BIGSERIAL PRIMARY KEY,
    angsuran_ke        SMALLINT NOT NULL,
    jatuh_tempo        DATE NOT NULL,
    pokok              NUMERIC(15,2) NOT NULL,
    margin             NUMERIC(15,2) NOT NULL,
    total_tagihan      NUMERIC(15,2) NOT NULL,
    status_pembayaran  VARCHAR(20) DEFAULT 'unpaid'
                       CHECK (status_pembayaran IN ('unpaid', 'partial', 'paid', 'overdue')),
    tanggal_bayar      DATE,
    created_at         TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    contract_id        BIGINT NOT NULL REFERENCES leasing.leasing_contract(contract_id) ON DELETE CASCADE
);

-- 6. payments <<payment>>
CREATE TABLE finance.payments (
    payment_id         BIGSERIAL PRIMARY KEY,
    nomor_bukti        VARCHAR(40) UNIQUE NOT NULL,
    jumlah_bayar       NUMERIC(15,2) NOT NULL,
    tanggal_bayar      DATE NOT NULL,
    metode_pembayaran  VARCHAR(30) NOT NULL,             -- transfer, tunai, virtual account, minimarket
    provider           VARCHAR(50),                       -- BCA VA, Alfamart, Indomaret, dll
    created_at         TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    contract_id        BIGINT NOT NULL REFERENCES leasing.leasing_contract(contract_id) ON DELETE CASCADE,
    schedule_id        BIGINT REFERENCES finance.payment_schedule(schedule_id) ON DELETE SET NULL
);

-- 7. leasing_contract_documents <<leasing>>
CREATE TABLE leasing.leasing_contract_documents (
    ldoc_id     BIGSERIAL PRIMARY KEY,
    file_name   VARCHAR(125) NOT NULL,
    file_size   DOUBLE PRECISION,
    file_type   VARCHAR(15) CHECK (file_type IN ('png','jpg','jpeg','pdf','doc','docx')),
    file_url    VARCHAR(255) NOT NULL,
    contract_id BIGINT NOT NULL REFERENCES leasing.leasing_contract(contract_id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Index performa query & searching
CREATE INDEX idx_kontrak_customer ON leasing.leasing_contract(customer_id);
CREATE INDEX idx_kontrak_motor    ON leasing.leasing_contract(motor_id);
CREATE INDEX idx_kontrak_product  ON leasing.leasing_contract(product_id);
CREATE INDEX idx_kontrak_status   ON leasing.leasing_contract(status);
CREATE INDEX idx_jadwal_kontrak   ON finance.payment_schedule(contract_id);
CREATE INDEX idx_bayar_kontrak    ON finance.payments(contract_id);
CREATE INDEX idx_task_kontrak     ON leasing.leasing_tasks(contract_id);
CREATE INDEX idx_task_role        ON leasing.leasing_tasks(role_id);
-- Schema: mst (master data)

DROP TABLE IF EXISTS mst.template_tasks CASCADE;
DROP TABLE IF EXISTS mst.template_task_attributes CASCADE;

-- 1. template_tasks <<mst>>
CREATE TABLE mst.template_tasks (
    teta_id     BIGSERIAL PRIMARY KEY,
    teta_name   VARCHAR(85) NOT NULL,  -- Nama tahapan, misal: "Pengajuan Awal", "Survei Lapangan"
    teta_role_id BIGINT NOT NULL REFERENCES account.roles(role_id) ON DELETE RESTRICT,
    -- optional
    description TEXT,                                     -- Deskripsi detail tahapan
    sequence_no SMALLINT DEFAULT 0,                       -- Urutan tahapan (untuk sorting alur)
    is_required BOOLEAN DEFAULT TRUE,                     -- optional
    created_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    call_function TEXT DEFAULT NULL
);

-- 2. template_task_attributes <<mst>>
-- Atribut / field / dokumen yang diperlukan di setiap tahapan
CREATE TABLE mst.template_task_attributes (
    tetat_id       BIGSERIAL PRIMARY KEY,
    tetat_name     VARCHAR(85) NOT NULL,                 -- Nama atribut, misal: "Upload KTP", "Foto Rumah Depan"
    tetat_teta_id  BIGINT NOT NULL REFERENCES mst.template_tasks(teta_id) ON DELETE CASCADE,
    description    TEXT,
    is_required    BOOLEAN DEFAULT TRUE,
    attribute_type VARCHAR(50),                            -- misal: 'file', 'text', 'date', 'boolean', 'number'
    created_at     TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- =============================================
-- INDEX untuk performa query, searching
-- =============================================
CREATE INDEX idx_template_tasks_role ON mst.template_tasks(teta_role_id);
CREATE INDEX idx_template_tasks_seq  ON mst.template_tasks(sequence_no);
CREATE INDEX idx_tetat_teta          ON mst.template_task_attributes(tetat_teta_id);


-- =============================================
-- Seed Data
-- =============================================

-- Relasikan role_id dari account.roles
-- Misal: SALES=3, SURVEYOR=4, ADMIN_CABANG=2, FINANCE=6, COLLECTION=5, CUSTOMER=7

-- 1. template_tasks (step alur leasing motor)
INSERT INTO mst.template_tasks (teta_name, teta_role_id, description, sequence_no, is_required) VALUES
('Input Pengajuan & Unggah Dokumen', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SALES'), 
 'Isi form pengajuan, unggah KTP, KK, slip gaji/foto usaha', 
 1, TRUE),

('Auto Scoring Awal & Pre-Approval', 
 (SELECT role_id FROM account.roles WHERE role_name = 'ADMIN_CABANG'), 
 'Sistem cek SLIK OJK, DSR, duplikasi data', 
 2, TRUE),

('Survei Lapangan / Home Visit', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SURVEYOR'), 
 'Kunjungi alamat, verifikasi, foto rumah, wawancara', 
 3, TRUE),

('Input Hasil Survei & Rekomendasi', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SURVEYOR'), 
 'Upload hasil survei & dokumen pendukung ke sistem', 
 4, TRUE),

('Review & Approval Final (ACC/Reject)', 
 (SELECT role_id FROM account.roles WHERE role_name = 'ADMIN_CABANG'), 
 'Analisis hasil survei + scoring, beri keputusan ACC', 
 5, TRUE),

('Akad & Tanda Tangan Kontrak', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SALES'), 
 'Customer tanda tangan perjanjian, polis asuransi di dealer/cabang', 
 6, TRUE),

('Pembayaran DP + Biaya Awal', 
 (SELECT role_id FROM account.roles WHERE role_name = 'FINANCE'), 
 'Verifikasi pembayaran DP, admin, asuransi, fidusia', 
 7, TRUE),

('Proses PO & Pembelian Unit ke Dealer', 
 (SELECT role_id FROM account.roles WHERE role_name = 'FINANCE'), 
 'Leasing bayar ke dealer, terbitkan PO', 
 8, TRUE),

('Delivery Motor ke Rumah Customer', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SALES'), 
 'Unit dikirim, serah terima + dokumen (STNK sementara)', 
 9, TRUE),
('Mulai Cicilan & Monitoring Pembayaran', 
 (SELECT role_id FROM account.roles WHERE role_name = 'COLLECTION'), 
 'Generate schedule angsuran, follow up pembayaran bulanan', 
 10, TRUE),

('System Closed', 
 (SELECT role_id FROM account.roles WHERE role_name = 'SYSTEM'), 
 'System automatically closed', 
 11, FALSE);  

-- 2. template_task_attributes (contoh atribut/dokumen per tahapan)
-- ini contoh saja bisa ditambahkan 
INSERT INTO mst.template_task_attributes (tetat_name, tetat_teta_id, description, is_required, attribute_type) VALUES
-- Tahap 1: Input Pengajuan
('Upload KTP', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Input Pengajuan & Unggah Dokumen'), 'Foto KTP asli', TRUE, 'file'),
('Upload KK', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Input Pengajuan & Unggah Dokumen'), 'Kartu Keluarga', TRUE, 'file'),
('Slip Gaji / Bukti Penghasilan', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Input Pengajuan & Unggah Dokumen'), '3 bulan terakhir atau surat usaha', TRUE, 'file'),

-- Tahap 3: Survei Lapangan
('Foto Rumah Depan & Sekitar', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Survei Lapangan / Home Visit'), 'Minimal 3-5 foto', TRUE, 'file'),
('Foto Selfie + KTP di Lokasi', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Survei Lapangan / Home Visit'), 'Verifikasi identitas', TRUE, 'file'),
('Catatan Wawancara', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Survei Lapangan / Home Visit'), 'Pekerjaan, penghasilan, kondisi rumah', TRUE, 'text'),

-- Tahap 7: Akad
('Tanda Tangan Digital / Fisik', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Akad & Tanda Tangan Kontrak'), 'Perjanjian pembiayaan', TRUE, 'file'),

-- Tahap 10: Delivery
('Foto Serah Terima Unit', (SELECT teta_id FROM mst.template_tasks WHERE teta_name = 'Delivery Motor ke Rumah Customer'), 'Customer terima motor + kunci', TRUE, 'file');
-- 1. roles <<account>>
INSERT INTO account.roles (role_name, description) VALUES
('SUPER_ADMIN', 'Akses penuh sistem, konfigurasi, user management'),
('ADMIN_CABANG', 'Admin cabang: manage user lokal, approve kontrak, lihat report'),
('SALES', 'Sales/marketing: input pengajuan baru, simulasi cicilan, follow up customer'),
('SURVEYOR', 'Surveyor lapangan: input hasil survei, upload foto rumah/lokasi'),
('COLLECTION', 'Collection/tagih: monitor jadwal bayar, follow up tunggakan'),
('FINANCE', 'Finance/akunting: proses pembayaran DP & cicilan, rekonsiliasi'),
('CUSTOMER', 'Nasabah portal: lihat kontrak sendiri, jadwal cicilan, bukti bayar'),
('SYSTEM', 'Akses untuk trigger pgsql atau external service');

-- 2. permissions
INSERT INTO account.permissions (permission_type, description) VALUES
('view_dashboard', 'Lihat dashboard utama & ringkasan data'),
('view_contract', 'Lihat daftar & detail kontrak leasing'),
('create_contract', 'Buat pengajuan kontrak baru'),
('approve_contract', 'Approve / tolak kontrak setelah survey'),
('view_survey', 'Lihat hasil survei & dokumen pendukung'),
('create_survey', 'Input hasil survei lapangan & upload foto'),
('view_payment', 'Lihat jadwal angsuran & riwayat pembayaran'),
('record_payment', 'Catat pembayaran manual / konfirmasi transfer'),
('manage_user', 'Kelola user, role, dan permission'),
('manage_oauth', 'Setup & edit OAuth provider (Google, Apple, dll)'),
('export_report', 'Download report excel/pdf (kontrak, pembayaran, dll)'),
('send_notif', 'Send notification to users');

-- 3. role_permission (mapping role ke permission)
-- gunakan metode select insert into dengan join with value 'SUPER_ADMIN', karena role_id bisa
--jadi digenerate tidak mulai dari 1
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r
CROSS JOIN account.permissions p
WHERE r.role_name = 'SUPER_ADMIN';

-- ADMIN_CABANG: sebagian kecuali manage_oauth
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r
CROSS JOIN account.permissions p
WHERE r.role_name = 'ADMIN_CABANG'
  AND p.permission_type != 'manage_oauth';

-- SALES
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'SALES'
  AND p.permission_type IN ('view_dashboard', 'view_contract', 'create_contract', 'view_payment', 'export_report');

-- SURVEYOR
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'SURVEYOR'
  AND p.permission_type IN ('view_dashboard', 'view_contract', 'view_survey', 'create_survey');

-- COLLECTION
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'COLLECTION'
  AND p.permission_type IN ('view_dashboard', 'view_contract', 'view_payment', 'record_payment');

-- FINANCE
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'FINANCE'
  AND p.permission_type IN ('view_dashboard', 'view_contract', 'view_payment', 'record_payment', 'export_report');

-- CUSTOMER (customer – sangat terbatas)
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'CUSTOMER'
  AND p.permission_type IN ('view_dashboard', 'view_contract', 'view_payment');

  -- CUSTOMER (customer – sangat terbatas)
INSERT INTO account.role_permission (role_id, permission_id)
SELECT r.role_id, p.permission_id
FROM account.roles r, account.permissions p
WHERE r.role_name = 'SYSTEM'
  AND p.permission_type IN ('send_notif', 'export_report');


-- 4. users <<account>>
-- Contoh user internal cabang Bandung + 1 nasabah demo
-- PIN contoh: 123456, 654321, dll → hash dulu di app!
INSERT INTO account.users (
    phone_number, email, full_name, password, pin_key, is_active, created_at
) VALUES
('+6281212345678', 'superadmin@leasingbdg.id', 'Andi - Super Admin', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor123456', TRUE, CURRENT_TIMESTAMP),
('+6281556789123', 'adminbdg@leasingbdg.id', 'Budi Admin - Admin Cabang', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor654321', TRUE, CURRENT_TIMESTAMP),
('+6281788990011', 'sales1@leasingbdg.id', 'Ani Sales - Marketing', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor112233', TRUE, CURRENT_TIMESTAMP),
('+6282198765432', 'surveyor1@leasingbdg.id', 'Dedi Surveyor - Lapangan', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor445566', TRUE, CURRENT_TIMESTAMP),
('+6285712345678', 'collection@leasingbdg.id', 'Asep Knalpot Collection - Tagih', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor778899', TRUE, CURRENT_TIMESTAMP),
('+6289612345678', 'finance@leasingbdg.id', 'Rina Finance - Akunting', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor990011', TRUE, CURRENT_TIMESTAMP),
('+6281314151617', 'kangdian@gmail.com', 'Kang Dian - Customer', NULL, '$argon2id$v=19$m=65536,t=3,p=4$examplehashfor121212', TRUE, CURRENT_TIMESTAMP),
('+621', 'system@gmail.com', 'System', NULL, NULL, TRUE, CURRENT_TIMESTAMP);

-- 5. user_roles <<account>>
-- Assign role (asumsi user_id mulai dari 1 sesuai insert di atas)
INSERT INTO account.user_roles (user_id, role_id, assigned_by) VALUES
(1, (SELECT role_id FROM account.roles WHERE role_name = 'SUPER_ADMIN'), 1),
(2, (SELECT role_id FROM account.roles WHERE role_name = 'ADMIN_CABANG'), 1),
(2, (SELECT role_id FROM account.roles WHERE role_name = 'SUPER_ADMIN'), 1),  -- admin cabang juga super
(3, (SELECT role_id FROM account.roles WHERE role_name = 'SALES'), 2),
(4, (SELECT role_id FROM account.roles WHERE role_name = 'SURVEYOR'), 2),
(5, (SELECT role_id FROM account.roles WHERE role_name = 'COLLECTION'), 2),
(6, (SELECT role_id FROM account.roles WHERE role_name = 'FINANCE'), 2),
(7, (SELECT role_id FROM account.roles WHERE role_name = 'CUSTOMER'), 2),
(8, (SELECT role_id FROM account.roles WHERE role_name = 'SYSTEM'), 1);

-- 6. oauth_providers <<account>>
-- Contoh setup untuk login Google & Apple (ganti client_id/secret dengan milikmu)
INSERT INTO account.oauth_providers (
    provider_name, client_id, client_secret, redirect_uri, issuer_url, active
) VALUES
('google', '123456789012-abcde.apps.googleusercontent.com', 'GOCSPX-your-secret-here-very-long', 'https://api.leasingbdg.id/auth/google/callback', 'https://accounts.google.com', TRUE),
('apple', 'com.leasingbdg.signinwithapple.service', 'your-apple-private-key-or-secret', 'https://api.leasingbdg.id/auth/apple/callback', 'https://appleid.apple.com', TRUE);


-- 1. motor_types (kategori utama Honda)
INSERT INTO dealer.motor_types (moty_name) VALUES
('Matic'),    -- skutik harian
('Sport'),    -- CBR, Sonic
('Classic'),  -- Stylo, retro style
('Bebek'),    -- Revo, Supra (jika perlu)
('Maxi');     -- PCX, ADV, Forza

-- 2. motors: contoh lengkap motor Honda saja 
INSERT INTO dealer.motors (
    merk, motor_type, tahun, warna, nomor_rangka, nomor_mesin, cc_mesin, nomor_polisi, 
    status_unit, harga_otr, motor_moty_id
) VALUES
-- Beat 
('Honda', 'Matic', 2026, 'Hitam', 'MH1JF41-001', 'JF41E-001', '109.5 cc', 'D 1234 ABC', 'ready', 18975000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),
('Honda', 'Matic', 2026, 'Merah', 'MH1JF41-002', 'JF41E-002', '109.5 cc', 'D 5678 DEF', 'ready', 19775000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Deluxe
('Honda', 'Matic', 2026, 'Putih', 'MH1JF41-003', 'JF41E-003', '109.5 cc', NULL, 'booked', 20575000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Deluxe Smart Key
('Honda', 'Matic', 2026, 'Abu-abu', 'MH1JF41-004', 'JF41E-004', '109.5 cc', 'D 9012 GHI', 'ready', 20075000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Beat Street

-- Genio & Scoopy
('Honda', 'Matic', 2026, 'Biru', 'MH1JF50-001', 'JF50E-001', '110 cc', 'D 3456 JKL', 'ready', 20175000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Genio CBS
('Honda', 'Matic', 2026, 'Hitam Metalik', 'MH1JF50-002', 'JF50E-002', '110 cc', NULL, 'ready', 23000000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Scoopy Fashion

-- Vario 
('Honda', 'Matic', 2026, 'Merah Doff', 'MH1JF60-001', 'JF60E-001', '124.8 cc', 'D 7890 MNO', 'ready', 23775000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Vario 125 CBS
('Honda', 'Matic', 2026, 'Hitam', 'MH1JF60-002', 'JF60E-002', '124.8 cc', 'D 1122 PQR', 'leased', 25600000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Vario 125 CBS-ISS
('Honda', 'Matic', 2026, 'Putih', 'MH1JF70-001', 'JF70E-001', '156.9 cc', NULL, 'ready', 28050000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Vario 160 CBS
('Honda', 'Matic', 2026, 'Abu-abu', 'MH1JF70-002', 'JF70E-002', '156.9 cc', 'D 3344 STU', 'ready', 31075000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- Vario 160 ABS

-- Stylo, ADV, PCX (mid-premium)
('Honda', 'Classic', 2026, 'Krem', 'MH1JF80-001', 'JF80E-001', '156.9 cc', NULL, 'ready', 28900000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Classic')),  -- Stylo 160 CBS
('Honda', 'Matic', 2026, 'Hitam', 'MH1JF90-001', 'JF90E-001', '156.9 cc', 'D 5566 VWX', 'ready', 37459000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Matic')),  -- ADV 160 CBS
('Honda', 'Maxi', 2026, 'Hitam Metalik', 'MH1JF100-001', 'JF100E-001', '156.9 cc', NULL, 'ready', 33400000, (SELECT moty_id FROM dealer.motor_types WHERE moty_name = 'Maxi'));  -- PCX 160 CBS

-- 3. motor_assets: contoh aset (foto unit)
INSERT INTO dealer.motor_assets (file_name, file_size, file_type, file_url, moas_motor_id) VALUES
('beat_cbs_hitam_2026.jpg', 1250000, 'jpg', 'https://storage.dealer.id/assets/beat_hitam.jpg', 1),
('vario160_abs_putih_side.jpg', 1800000, 'jpg', 'https://storage.dealer.id/assets/vario160_abs.jpg', 10),
('stylo_krem_retro_front.jpg', 2100000, 'jpg', 'https://storage.dealer.id/assets/stylo_krem.jpg', 11),
('pcx160_hitam_3d_view.pdf', 850000, 'pdf', 'https://storage.dealer.id/docs/pcx160_brosur.pdf', 12),
('adv160_hitam_action.jpg', 1500000, 'jpg', 'https://storage.dealer.id/assets/adv160.jpg', 12);

-- 4. customers: contoh 2 customes di Bandung
INSERT INTO dealer.customers (
    nik, nama_lengkap, tanggal_lahir, no_hp, email, pekerjaan, perusahaan, salary, location_id
) VALUES
('3273010101010001', 'Kang Dian', '1990-05-15', '0221234567', 'kangdian@gmail.co.id', 'Programmer', 'PT. Codeid', 150000000, (SELECT location_id FROM mst.locations LIMIT 1)),
('3273010202020002', 'Winona', '1985-08-20', '081234567890', 'winona@gmail.co.id', 'Tiktok influecer', '-', 120000000, (SELECT location_id FROM mst.locations WHERE street_address LIKE '%Soekarno Hatta%' LIMIT 1));
-- 1. leasing_product 
INSERT INTO leasing.leasing_product (kode_produk, nama_produk, tenor_bulan, dp_persen_min, dp_persen_max, bunga_flat, admin_fee, asuransi) VALUES
('DP-RINGAN-24', 'DP Ringan 24 Bulan', 24, 10.00, 20.00, 1.20, 350000, TRUE),  -- DP min 10%, bunga flat 1.2%/bln
('SUPER-KILAT-12', 'Super Kilat 12 Bulan', 12, 25.00, 40.00, 1.00, 500000, TRUE),
('BEBAS-1TH-36', 'Bebas Angsuran 1 Tahun Pertama (36 bln)', 36, 15.00, 30.00, 1.15, 400000, TRUE),
('STANDAR-48', 'Standar Tenor Panjang 48 Bulan', 48, 20.00, 35.00, 1.30, 300000, TRUE),
('LOW-DP-36', 'Low DP Mulai 500rb (promo Beat)', 36, 5.00, 15.00, 1.25, 450000, TRUE);

-- 2. leasing_contract (contoh 3 kontrak aktif, link ke customer_id=1, motor_id dari sebelumnya)
-- Asumsi customer_id=1 (Kang Dian), motor_id=1 (Beat Hitam), product_id=1
INSERT INTO leasing.leasing_contract (
    contract_number, request_date, tanggal_akad, tanggal_mulai_cicil, tenor_bulan,
    nilai_kendaraan, dp_dibayar, pokok_pinjaman, total_pinjaman, cicilan_per_bulan, status,
    customer_id, motor_id, product_id
) VALUES
('KTR-2026-001', '2026-01-15', '2026-02-01', '2026-03-01', 24,
 18975000, 3000000, 15975000, 18700000, 779166, 'active', 1, 1, (SELECT product_id FROM leasing.leasing_product where kode_produk='DP-RINGAN-24')),  -- Beat Hitam, DP Ringan
('KTR-2026-002', '2026-02-05', '2026-02-20', '2026-03-20', 36,
 28050000, 5000000, 23050000, 28000000, 777777, 'approved', 1, 9, (SELECT product_id FROM leasing.leasing_product where kode_produk='BEBAS-1TH-36')),  -- Vario 160, Bebas 1 Th
('KTR-2026-003', '2026-02-08', NULL, NULL, 12,
 33400000, 8000000, 25400000, 28000000, 2333333, 'draft', 2, 12, (SELECT product_id FROM leasing.leasing_product where kode_produk='SUPER-KILAT-12'));  -- PCX, Super Kilat

-- 3. leasing_tasks (implementasi task untuk kontrak 1, link role dari account.roles)
-- Asumsi role_id SALES=3, SURVEYOR=4, ADMIN_CABANG=2, FINANCE=6
INSERT INTO leasing.leasing_tasks (task_name, startdate, enddate, sequence_no,status, contract_id, role_id) VALUES
('Input Pengajuan & Unggah Dokumen', '2026-01-15', '2026-01-20', 1,'completed', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SALES')),  -- SALES
('Auto Scoring Awal & Pre-Approval', '2026-01-25', '2026-01-28', 2,'completed', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='ADMIN_CABANG')),-- ADMIN_CABANG
('Survei Lapangan / Home Visit', '2026-01-30', '2026-02-01', 3,'completed', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SURVEYOR')), -- SURVEYOR
('Input Hasil Survei & Rekomendasi', '2026-02-01', '2026-02-05', 4,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SURVEYOR')),-- SURVEYOR
('Review & Approval Final (ACC/Reject)', '2026-02-01', '2026-02-05', 5,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='ADMIN_CABANG')),-- ADMIN_CABANG
('Akad & Tanda Tangan Kontrak', '2026-02-01', '2026-02-05', 6,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SALES')),--SALES
('Pembayaran DP + Biaya Awal', '2026-02-01', '2026-02-05', 7,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='FINANCE')),
('Proses PO & Pembelian Unit ke Dealer', '2026-02-01', '2026-02-05', 8,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='FINANCE')),
('Delivery Motor ke Rumah Customer', '2026-02-01', '2026-02-05', 9,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SALES')),
('Mulai Cicilan & Monitoring Pembayaran', '2026-02-01', '2026-02-05', 10,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='COLLECTION')),
('System Closed', '2026-02-01', '2026-02-05', 11,'inprogress', 
(SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), 
(SELECT role_id FROM account.roles WHERE role_name='SYSTEM'));


-- 4. leasing_tasks_attributes (contoh atribut untuk task survei kontrak 1)
INSERT INTO leasing.leasing_tasks_attributes (tasa_name, tasa_value, tasa_status, tasa_task_id) VALUES
('Foto Rumah Depan', 'https://storage/.../rumah_depan.jpg', 'completed', 
    (select task_id FROM leasing.leasing_tasks where task_name='Input Pengajuan & Unggah Dokumen')),
('Catatan Wawancara', 'Penghasilan stabil, rumah sendiri', 'completed', (select task_id FROM leasing.leasing_tasks where task_name='Input Pengajuan & Unggah Dokumen')),
('Foto Selfie + KTP', 'https://storage/.../selfie_ktp.jpg', 'completed', (select task_id FROM leasing.leasing_tasks where task_name='Input Pengajuan & Unggah Dokumen'));

-- 5. payment_schedule (untuk kontrak 1, tenor 24 bln)
INSERT INTO finance.payment_schedule (angsuran_ke, jatuh_tempo, pokok, margin, 
total_tagihan, status_pembayaran, contract_id) VALUES
(1, '2026-03-01', 664062, 115104, 779166, 'unpaid', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001')),
(2, '2026-04-01', 664062, 115104, 779166, 'unpaid', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001')),
(24, '2028-02-01', 664062, 115104, 779166, 'unpaid', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'));

-- 6. payments (contoh pembayaran DP untuk kontrak 1)
INSERT INTO finance.payments (nomor_bukti, jumlah_bayar, tanggal_bayar, metode_pembayaran, provider, contract_id, schedule_id) VALUES
('DP-KTR001-20260201', 3000000, '2026-02-01', 'transfer', 'BCA VA', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'), NULL);

-- 7. leasing_contract_documents (dokumen kontrak 1)
INSERT INTO leasing.leasing_contract_documents (file_name, file_size, file_type, file_url, contract_id) VALUES
('KTP_KangDian.jpg', 450000, 'jpg', 'https://storage/.../ktp.jpg', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001')),
('Perjanjian_Akad.pdf', 1200000, 'pdf', 'https://storage/.../akad.pdf', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001')),
('Foto_Unit_Beat.jpg', 800000, 'jpg', 'https://storage/.../beat_unit.jpg', (SELECT contract_id from leasing.leasing_contract where contract_number='KTR-2026-001'));