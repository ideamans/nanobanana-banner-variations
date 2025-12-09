#!/bin/bash

mkdir -p generated

./banner-gen banner 160x600 generated/banner-160x600.jpg
./banner-gen banner 300x250 generated/banner-300x250.jpg
./banner-gen banner 728x90 generated/banner-728x90.jpg
./banner-gen banner 320x50 generated/banner-320x50.jpg
./banner-gen banner 300x600 generated/banner-300x600.jpg
./banner-gen banner 1200x628 generated/banner-1200x628.jpg

echo "Done!"
