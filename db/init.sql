CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS staffs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_staffs_username ON staffs(username);

-- Note: The password hash here is for 'password123' generated with bcrypt (cost 10).
INSERT INTO staffs (username, password_hash, hospital)
VALUES 
('admin', '$2a$10$wE1.tA0bK2D.3C40rZ99euQf2n6g6aT3400d720bN2P9z2Z0.Z3', 'hospital-a'),
('nurse_a', '$2a$10$wE1.tA0bK2D.3C40rZ99euQf2n6g6aT3400d720bN2P9z2Z0.Z3', 'hospital-a'),
('nurse_b', '$2a$10$wE1.tA0bK2D.3C40rZ99euQf2n6g6aT3400d720bN2P9z2Z0.Z3', 'hospital-b')
ON CONFLICT (username) DO NOTHING;

CREATE TABLE IF NOT EXISTS patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name_th VARCHAR(255),
    middle_name_th VARCHAR(255),
    last_name_th VARCHAR(255),
    first_name_en VARCHAR(255),
    middle_name_en VARCHAR(255),
    last_name_en VARCHAR(255),
    date_of_birth VARCHAR(10),
    patient_hn VARCHAR(50),
    national_id VARCHAR(20),
    passport_id VARCHAR(20),
    phone_number VARCHAR(20),
    email VARCHAR(255),
    gender VARCHAR(1),
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_patients_hospital ON patients(hospital);
CREATE INDEX IF NOT EXISTS idx_patients_national_id ON patients(national_id);
CREATE INDEX IF NOT EXISTS idx_patients_passport_id ON patients(passport_id);

INSERT INTO patients (first_name_th, last_name_th, first_name_en, last_name_en, date_of_birth, patient_hn, national_id, passport_id, phone_number, email, gender, hospital)
VALUES 
('สมหญิง', 'รักดี', 'Somying', 'Rakdee', '1985-05-15', 'HN-002', '', 'AB1234567', '0898765432', 'somying@example.com', 'F', 'hospital-a'),
('มานะ', 'อดทน', 'Mana', 'Odtol', '2000-10-20', 'HN-003', '9876543210987', '', '0887766554', 'mana@example.com', 'M', 'hospital-b'),
('สมชาย', 'ใจดี', 'Somchai', 'Jaidee', '1990-01-01', 'HN-001', '1234567890123', '', '0812345678', 'somchai@example.com', 'M', 'hospital-a')
ON CONFLICT DO NOTHING;
