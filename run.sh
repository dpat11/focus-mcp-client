#!/bin/bash

set -e

go build -o focus-mcp-client .
echo 'Build complete: ./focus-mcp-client'

./focus-mcp-client
