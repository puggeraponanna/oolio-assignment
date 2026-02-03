#!/bin/bash

BASE_DIR="couponbase"
FILES=("couponbase1" "couponbase2" "couponbase3")
URL_PREFIX="https://orderfoodonline-files.s3.ap-southeast-2.amazonaws.com"

mkdir -p "$BASE_DIR"

for file in "${FILES[@]}"; do
    if [ ! -f "$BASE_DIR/$file" ]; then
        echo "Downloading $file"
        curl -L "$URL_PREFIX/$file.gz" --output "$BASE_DIR/$file.gz"
        echo "Extracting $file"
        gunzip "$BASE_DIR/$file.gz"
    else
        echo "$file already exists"
    fi
done

echo "Coupon download complete."
