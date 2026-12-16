-- User group images are no longer supported.
-- Dropped only if present (fresh installs never create it).
drop table if exists "user_group_images";
