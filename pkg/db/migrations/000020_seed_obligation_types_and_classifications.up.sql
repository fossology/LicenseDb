-- SPDX-FileCopyrightText: 2026 Utkarsh Sharma <utkarsh4.sharma005@gmail.com>
-- SPDX-License-Identifier: GPL-2.0-only

-- Obligations cannot be created until these tables hold the allowed values.
-- Rows that already exist (including deactivated ones) are left untouched.
INSERT INTO obligation_types (type) VALUES
    ('OBLIGATION'),
    ('RISK'),
    ('RESTRICTION'),
    ('RIGHT')
ON CONFLICT DO NOTHING;

INSERT INTO obligation_classifications (classification, color) VALUES
    ('GREEN', '#00FF00'),
    ('WHITE', '#FFFFFF'),
    ('YELLOW', '#FFDE21'),
    ('RED', '#FF0000')
ON CONFLICT DO NOTHING;
