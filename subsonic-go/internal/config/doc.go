// Package config provides typed configuration for all Subsonic Go services.
//
// Configuration is loaded from environment variables and optional YAML files.
// All services share common configuration (database, logging) while each
// service has its own section for service-specific settings.
//
// Configuration structure:
//
//	database:
//	  host: localhost
//	  port: 5432
//	  name: subsonic
//	  user: subsonic
//	  password: ${DB_PASSWORD}
//
//	storage:
//	  provider: local  # local, nas, or s3
//	  media_paths:
//	    - /music
//	    - /videos
//	  cache_path: /var/cache/subsonic
//	  # For S3-compatible storage:
//	  # s3:
//	  #   endpoint: https://s3.amazonaws.com
//	  #   bucket: my-media-bucket
//	  #   region: us-east-1
//	  #   access_key_id: ${AWS_ACCESS_KEY_ID}
//	  #   secret_access_key: ${AWS_SECRET_ACCESS_KEY}
//
//	core_app:
//	  listen_addr: :8080
//	  media_service_url: http://media-service:8081
//
//	media_service:
//	  listen_addr: :8081
//	  transcode_dir: /var/cache/subsonic/transcode
//
//	worker:
//	  listen_addr: :8082  # Internal health endpoint only
//	  scan_interval: 5m
//	  concurrent_scans: 2
package config
