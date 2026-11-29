-- Disable the original sample accounts by stable ID, not by email.
-- Revoke known passwords even if the account is later reactivated.
UPDATE users
SET is_active = false, password = '!disabled-demo-account', updated_at = NOW()
WHERE id IN (
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
    'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33'
);
