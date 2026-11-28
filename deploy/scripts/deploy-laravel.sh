#!/usr/bin/env bash
set -euo pipefail

# Langkah 4: Optimasi Laravel untuk lingkungan produksi
cd /var/www/pemweb2-laravel

composer install --no-dev --optimize-autoloader
php artisan config:cache
php artisan route:cache
php artisan view:cache
php artisan migrate --force
