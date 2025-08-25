package main

// all known presets should go right here so that they are available when
// requested over HTTP.
import (
	_ "github.com/chaindead/gnomock/preset/azurite"
	_ "github.com/chaindead/gnomock/preset/cassandra"
	_ "github.com/chaindead/gnomock/preset/cockroachdb"
	_ "github.com/chaindead/gnomock/preset/elastic"
	_ "github.com/chaindead/gnomock/preset/influxdb"
	_ "github.com/chaindead/gnomock/preset/k3s"
	_ "github.com/chaindead/gnomock/preset/kafka"
	_ "github.com/chaindead/gnomock/preset/localstack"
	_ "github.com/chaindead/gnomock/preset/mariadb"
	_ "github.com/chaindead/gnomock/preset/memcached"
	_ "github.com/chaindead/gnomock/preset/mongo"
	_ "github.com/chaindead/gnomock/preset/mssql"
	_ "github.com/chaindead/gnomock/preset/mysql"
	_ "github.com/chaindead/gnomock/preset/postgres"
	_ "github.com/chaindead/gnomock/preset/rabbitmq"
	_ "github.com/chaindead/gnomock/preset/redis"
	_ "github.com/chaindead/gnomock/preset/splunk"
	_ "github.com/chaindead/gnomock/preset/vault"
	// new presets go here.
)
