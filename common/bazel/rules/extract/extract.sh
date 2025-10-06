#!/usr/bin/env bash

set -euo pipefail

wrap() {
  out=$("$@" 2>&1)
  ret="$?"
  if [[ "$ret" -ne 0 ]]; then
    echo "${out}" >&2
    exit "${ret}"
  fi
}

ARCHIVE="${1}"
OUT_DIR="${2}"
EXCLUDE_FILES="${3}"
BASENAME=$(basename "${ARCHIVE}")

mkdir -p "${OUT_DIR}"

function get_realpath() {
  [[ "${1}" == "/*" ]] && echo "${1}" || echo "${PWD}/${1#./}"
}

function debunpack () {
  if command -v dpkg &> /dev/null
  then
    dpkg -x "${1}" "${2}"
  elif command -v ar &> /dev/null
  then
    deb_path=$(get_realpath "${1}")
    out_dir=$(get_realpath "${2}")
    pushd "${out_dir}"
      ar -x "${deb_path}" "data.tar.xz"
      pixz -dc < "data.tar.xz" | tar xv -C "${out_dir}"
      rm "data.tar.xz"
    popd
  else
    exit 1
  fi
}

function dmgunpack () {
  if ! uname -s | grep -iqE '^Darwin$'; then
    echo "This script is expected to run on macOS only"
    exit 1
  fi

  OUT_ARCHIVE="$(basename -- "${1}").tar"

  echo "Creating tempdir ..."
  MOUNTPOINT=$(mktemp -d -t convertdmg)

  echo "Attaching image ..."
  hdiutil attach -noverify -mountpoint "${MOUNTPOINT}" "${1}"

  echo "Packing tarball from the image mounted ..."
  tar c -C "${MOUNTPOINT}" . | pigz -9c >"${OUT_ARCHIVE}"

  echo "Detaching image ..."
  hdiutil detach "${MOUNTPOINT}"

  echo "Cleaning up ..."
  rm -rf "${MOUNTPOINT}"

  echo "Extracting..."
  tar xvf "${OUT_ARCHIVE}" -C "${2}"
}

case $BASENAME in
*.deb)
  wrap debunpack "${ARCHIVE}" "${OUT_DIR}"
  ;;
*.dmg)
  wrap dmgunpack "${ARCHIVE}" "${OUT_DIR}"
  ;;
*.tar)
  wrap tar xvf "${ARCHIVE}" -C "${OUT_DIR}"
  ;;
*.tar.bz2)
  # shellcheck disable=SC2046
  wrap $(pbzip2 -dc < "${ARCHIVE}" | tar x -C "${OUT_DIR}")
  ;;
*.tbz2)
  # shellcheck disable=SC2046
  wrap $(pbzip2 -dc < "${ARCHIVE}" | tar x -C "${OUT_DIR}")
  ;;
*.tar.gz)
  # shellcheck disable=SC2046
  wrap $(pigz -dc < "${ARCHIVE}" | tar x -C "${OUT_DIR}")
  ;;
*.tgz)
  # shellcheck disable=SC2046
  wrap $(pigz -dc < "${ARCHIVE}" | tar x -C "${OUT_DIR}")
  ;;
*.tar.Z)
  # shellcheck disable=SC2046
  wrap $(pigz -dc < "${ARCHIVE}" | tar x -C "${OUT_DIR}")
  ;;
*.zip)
  wrap unzip "${ARCHIVE}" -d "${OUT_DIR}"
  ;;
*)
  echo "file type is not supported: ${ARCHIVE}" >&2
  exit 1
  ;;
esac

if [[ -n "${EXCLUDE_FILES}" ]]; then
  for path in ${EXCLUDE_FILES}
  do
    rm "${OUT_DIR}/${path}"
  done
fi
