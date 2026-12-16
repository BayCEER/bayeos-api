-- Recreate the user group image table for the rollback case.
CREATE TABLE user_group_images (
 id SERIAL PRIMARY KEY,
 group_id INTEGER NOT NULL,
 image_data BYTEA NOT NULL,
 mime_type TEXT NOT NULL DEFAULT 'image/jpeg'
);

CREATE UNIQUE INDEX uk_user_group_images_group_id ON user_group_images (group_id);

ALTER TABLE user_group_images ADD CONSTRAINT fk_user_group_images_user_group
    FOREIGN KEY (group_id) REFERENCES user_group (id) MATCH SIMPLE
    ON UPDATE CASCADE
    ON DELETE CASCADE;
