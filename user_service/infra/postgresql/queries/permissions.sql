-- name: GetPermissionByID :one
select 
	p.name,
	p.id
from 
	permissions p
where 
	p.id = $1;

-- name: GetPermissions :many
select 
	p.name,
	p.id,
	p.created_at 
from 
	permissions p
where
	p.created_at >= $1
	and p.id <> $2
order by
	p.created_at
limit $3;

-- name: CreatePermission :one
insert into permissions (name) values ($1)
returning id;

-- name: DeletePermission :exec
delete from permissions p
where p.id = $1;