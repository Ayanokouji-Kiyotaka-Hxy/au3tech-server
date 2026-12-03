INSERT INTO `users` (`name`, `email`, `password`, `role`)
SELECT
    'admin',
    'admin@au3tech.com',
    '$2a$10$QooIVCElS0i6HCbbBBkrl.BhcLxwmOQzW7Wh/d0FnAJrOoWoQqrD.',
    'admin'
WHERE NOT EXISTS (
    SELECT 1
    FROM `users`
    WHERE `email` = 'admin@au3tech.com'
);
