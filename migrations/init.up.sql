create schema if not exists media;

create table if not exists media.media (
    id bigserial primary key,
    url text not null,
    filename text not null,
    ext text not null,
    size bigint not null,
    created_at timestamptz not null default now()
);