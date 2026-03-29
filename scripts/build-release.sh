#!/bin/bash
# Build release binaries for all platforms

set -e

VERSION=${1:-"dev"}
OUTPUT_DIR="dist"

echo "Building Go-CRUD-API v${VERSION}"
echo "================================"

# Clean previous builds
rm -rf ${OUTPUT_DIR}
mkdir -p ${OUTPUT_DIR}

# Build function
build() {
    local GOOS=$1
    local GOARCH=$2
    local OUTPUT="${OUTPUT_DIR}/go-crud-api-${GOOS}-${GOARCH}"
    
    if [ "$GOOS" = "windows" ]; then
        OUTPUT="${OUTPUT}.exe"
    fi
    
    echo "Building ${GOOS}/${GOARCH}..."
    
    CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} go build \
        -ldflags="-s -w -X main.version=${VERSION}" \
        -o ${OUTPUT} \
        ./cmd/server/main.go
    
    # Create archive
    local ARCHIVE_NAME="go-crud-api-${VERSION}-${GOOS}-${GOARCH}"
    local ARCHIVE_DIR="${OUTPUT_DIR}/${ARCHIVE_NAME}"
    
    mkdir -p ${ARCHIVE_DIR}
    cp ${OUTPUT} ${ARCHIVE_DIR}/
    cp config.yaml ${ARCHIVE_DIR}/
    cp .env.example ${ARCHIVE_DIR}/.env
    cp cors.txt ${ARCHIVE_DIR}/
    cp firewall.txt ${ARCHIVE_DIR}/
    cp LICENSE ${ARCHIVE_DIR}/
    cp README.md ${ARCHIVE_DIR}/
    cp QUICKSTART.md ${ARCHIVE_DIR}/
    cp CONFIGURATION.md ${ARCHIVE_DIR}/
    
    cd ${OUTPUT_DIR}
    if [ "$GOOS" = "windows" ]; then
        zip -r ${ARCHIVE_NAME}.zip ${ARCHIVE_NAME}
    else
        tar czf ${ARCHIVE_NAME}.tar.gz ${ARCHIVE_NAME}
    fi
    rm -rf ${ARCHIVE_NAME}
    cd ..
    
    echo "✓ Created ${ARCHIVE_NAME}"
}

# Build for all platforms
build linux amd64
build linux arm64
build linux arm
build darwin amd64
build darwin arm64
build windows amd64

# Generate checksums
cd ${OUTPUT_DIR}
sha256sum * > checksums.txt
cd ..

echo ""
echo "✓ Build complete!"
echo "  Binaries in: ${OUTPUT_DIR}/"
echo ""
echo "To test a binary:"
echo "  cd ${OUTPUT_DIR}"
echo "  ./go-crud-api-linux-amd64"
