create database catalog;
create database library;
\connect catalog
create table games(id bigserial primary key,data jsonb not null);
create table catalog_version(revision bigint not null);
insert into catalog_version values(1);
create function bump() returns trigger language plpgsql as $$begin update catalog_version set revision=revision+1;return null;end$$;
create trigger changed after insert or update on games for each statement execute function bump();
create table projection(user_id bigint,game_id bigint,version bigint,data jsonb,primary key(user_id,game_id));
insert into games(data) values ('{"title":"Cyberpunk 2077","genre":"RPG","tags":["киберпанк","открытый мир"],"age":"18+"}'),('{"title":"Deus Ex","genre":"RPG","tags":["киберпанк"]}'),('{"title":"Skyrim","genre":"RPG","tags":["открытый мир"]}');
\i /seed-games.sql
\connect library
create table users(id bigserial primary key,name text not null);
create table entries(user_id bigint references users,game_id bigint,data jsonb not null,primary key(user_id,game_id));
create table outbox(id bigserial primary key,user_id bigint,game_id bigint,data jsonb not null);
create table if not exists avatars(user_id bigint primary key references users, data bytea not null);
