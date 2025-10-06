well_known_browsers = {
    "chromium": {
        "osx": "bazel:chrome:chromium/chromium_osx_amd64/chrome-mac/Chromium.app/Contents/MacOS/Chromium:headless",
        "linux": "chrome:/usr/bin/chromium-browser:headless",
    },
    "firefox": {
        "osx": "bazel:firefox:firefox/firefox_osx_amd64/Firefox.app/Contents/MacOS/firefox:headless",
        "linux": "firefox:/usr/bin/firefox:headless",
    },
    "safari": {
        "osx": "safari",
    },
}

browsers_platform_map = {
    "chromium": select({
        "@platforms//os:osx": [well_known_browsers["chromium"]["osx"]],
        "@platforms//os:linux": [well_known_browsers["chromium"]["linux"]],
    }),
    "firefox": select({
        "@platforms//os:osx": [well_known_browsers["firefox"]["osx"]],
        "@platforms//os:linux": [well_known_browsers["firefox"]["linux"]],
    }),
    "safari": select({
        "@platforms//os:osx": [well_known_browsers["safari"]["osx"]],
    }),
}

known_standalone_browsers = select({
    "@platforms//os:osx": [
        "//common/bazel/rules/testcafe/known_browsers/chromium:chromium_osx_amd64",
        "//common/bazel/rules/testcafe/known_browsers/firefox:firefox_osx_amd64",
    ],
    "//conditions:default": [],
})
