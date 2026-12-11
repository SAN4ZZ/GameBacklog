create table if not exists avatars(user_id bigint primary key references users, data bytea not null);
