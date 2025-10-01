## Single Leader

In this project I create the Database with Docker compose.

### 1. Setup

The docker compose will create 2 database `db_leader` and `db_follower`. We can see [click](https://github.com/Agam33/db-practice/blob/main/single-leader/docker-compose.yaml)

### 2. Configuration Leader

copy `postgresql.conf` and `pg_hba.conf` from db_leader container into
our project because we want to edit the file.

```yaml
docker cp <container>:{container_path} {project_path}

## pg_hba.conf
docker cp db_leader:/var/lib/postgresql/data/pg_hba.conf ./config/pg_hba.conf

## postgresql.conf
docker cp db_leader:/var/lib/postgresql/data/postgresql.conf ./config/postgresql.conf
```

##### postgresql.conf

```yaml
listen_addresses = '*'
wal_level = replica
max_wal_senders = 10
wal_keep_size = 64MB
```

##### pg_hba.conf

```yaml
# Allow replication connections (dev)
host    replication    follower_1    172.18.0.0/16    md5
# or to specific IP e.g. 172.18.0.3/32
```

for check ip in container:

```yaml
docker inspect -f '{{range.NetworkSettings.Networks}}{{.IPAddress}}{{end}}' <container>
```

don't forget to restart `db_leader`

```yaml
docker restart db_leader
```

Now we already have configuration. The next step, we will create role replication on the leader.

### 3. Create role replication on the leader

```yaml
docker exec -it db_leader psql -U admin -d testdb

CREATE ROLE follower_1 WITH REPLICATION LOGIN PASSWORD 'follower_1';

\du # get list role
```

the role password will use later for backup authentication.

### 4. Remove all data on the `db_follower`

```yaml
docker exec -it db_follower bash
rm -rf /var/lib/postgresql/data/*
```

We remove all data because we want to copy all the data from `db_leader`.

### 5. Copy all data from `db_leader`

It this step our terminal position should be on `db_follower`.
Copy all data from `db_leader`, and then for the authentication, we use the role password

```yaml
pg_basebackup -h db_leader -U follower_1 -D /var/lib/postgresql/data -P -R
```

- `-h db_leader` leader host (service name)
- `-U follower_1` user replication
- `-D /var/lib/postgresql/data` the target
- `-P` progress bar (optional)
- `-R` create `standby.signal` & `postgresql.auto.conf` the follower now ready to stream

If you have an error like this, try again to remove all data from follower because we want the follower data should be empty.

```yaml
pg_basebackup: error: directory "/var/lib/postgresql/data" exists but is not empty
```

now restart the `db_follower`

```yaml
docker restart db_follower
```

Check the follower from `db_leader`

```yaml
SELECT pid, usename, client_addr, state FROM pg_stat_replication;
```

the result should be like this:

```sql
pid | usename | client_addr | state
-----+------------+-------------+-----------
58 | follower_1 | 172.18.0.3 | streaming
```

### 6. Test

Insert the data from `db_leader`

```yaml
INSERT INTO users (name) VALUES ('Test1'), ('Test2');
```

then check on `db_follower`

```yaml
SELECT * FROM users;
```
