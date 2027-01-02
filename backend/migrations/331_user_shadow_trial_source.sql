-- 静默限制: accounts restricted only because their browser had already taken a sign-up trial get their own
-- source, auto_trial. They can pay online; 'auto' (linked to a banned or admin-restricted account) and
-- 'admin' still can't. SignupTrialGuard writes the new value from now on; this moves the existing rows.
UPDATE user_shadows SET source = 'auto_trial'
WHERE source = 'auto' AND reason LIKE '%同浏览器的账号 #%已领过注册试用';
