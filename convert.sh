#!/bin/bash

# Convert PNG files in original/ to JPG in root directory
# Quality: 90, Chroma subsampling: 4:4:4

for png in original/*.png; do
    filename=$(basename "$png" .png)
    echo "Converting: $png -> ${filename}.jpg"
    convert "$png" -quality 90 -sampling-factor 1x1 "${filename}.jpg"
done

echo "Done!"
