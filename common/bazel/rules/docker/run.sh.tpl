#!/usr/bin/env bash

set -euo pipefail

# Resolve the docker tool path
DOCKER="%{docker_tool_path}"
DOCKER_FLAGS="%{docker_flags}"

if [[ -z "$DOCKER" ]]; then
    echo >&2 "error: docker not found; do you need to manually configure the docker toolchain?"
    exit 1
fi

# Load the image and remember its name
image_id=$(%{image_id_extractor_path} %{image_tar})
$DOCKER $DOCKER_FLAGS load -i %{image_tar}

STAMP_ENV_FILE="%{stamp_env_file}"
STAMP_ENV_FILE_FLAGS=""

if [[ -n "$STAMP_ENV_FILE" ]]; then
    cat "%{static_status}" | awk '{print $1"="$2}' > "%{stamp_env_file}"
    cat "%{volatile_status}" | awk '{print $1"="$2}' >> "%{stamp_env_file}"
    STAMP_ENV_FILE_FLAGS="--env-file $STAMP_ENV_FILE"
fi

id=$($DOCKER $DOCKER_FLAGS create %{docker_run_flags} $STAMP_ENV_FILE_FLAGS --env-file %{env_file_path} $image_id %{command})

EXTRA_FILES=(%{extra_files})
EXTRA_FILES_DIR="%{extra_files_dir}"

if [[ -n "$EXTRA_FILES" ]]; then
    for f in "${EXTRA_FILES[@]}"; do
        $DOCKER $DOCKER_FLAGS cp -L "$f" "$id":"$EXTRA_FILES_DIR"
    done
fi

TAR_FILES=(%{tar_files})

if [[ -n "$TAR_FILES" ]]; then
    for f in "${TAR_FILES[@]}"; do
        $DOCKER $DOCKER_FLAGS cp - "$id":"/" <"$f"
    done
fi

$DOCKER $DOCKER_FLAGS start $id

retcode=$($DOCKER $DOCKER_FLAGS wait $id)

# Print any error that occurred in the container.
if [ $retcode != 0 ]; then
    $DOCKER $DOCKER_FLAGS logs $id && false
fi

EXTRACT_FILE="%{extract_file}"

if [ -n "${EXTRACT_FILE}" ]; then
    $DOCKER $DOCKER_FLAGS cp $id:"$EXTRACT_FILE" %{output}
fi

EXTRACT_FILES=(%{extract_file_inputs})
EXTRACT_OUTPUTS=(%{extract_outputs})

if [ -n "${#EXTRACT_FILES[@]}" ]; then
    for i in "${!EXTRACT_FILES[@]}"; do
        INPUT="${EXTRACT_FILES[$i]}"
        OUTPUT="${EXTRACT_OUTPUTS[$i]}"
        $DOCKER $DOCKER_FLAGS cp $id:"$INPUT" "$OUTPUT"
    done
fi

$DOCKER $DOCKER_FLAGS rm $id
