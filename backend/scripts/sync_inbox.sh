#!/usr/bin/env bash
set -e
curl -s -X POST http://localhost:8091/api/v1/sync \
  -H "Content-Type: application/json" \
  -d '{"output_dir": "/home/justin/Dropbox/MercuryDasha/sessions/inbox", "all": true}'
echo ""
