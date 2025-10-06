import type TestcafeFactory from 'testcafe';
import path from 'path';
import http from 'http';
import fs from 'fs';

const tsconfigPaths = require('tsconfig-paths');
const tsconfig = tsconfigPaths.loadConfig();
if (tsconfig.resultType === 'success') {
    tsconfigPaths.register({
        baseUrl: process.cwd(),
        paths: tsconfig.paths,
    });
}

const argv = require('minimist')(process.argv.slice(2));
const testcafeBinaries = require('testcafe-browser-tools/lib/binaries');

// use macOS testcafe-browser-tools binary if specified
if (testcafeBinaries.default.app && testcafeBinaries.default.app.includes('MacOS')) {
    delete testcafeBinaries['default'];
    testcafeBinaries.default = {
        app: path.resolve(
            path.join(__dirname, './bin/mac/BrowserTools.app/Contents/MacOS/testcafe-browser-tools')
        ),
        open: 'open',
        findWindow: 'find-window',
        getWindowSize: 'get-window-size',
        getWindowBounds: 'get-window-bounds',
        getWindowMaxBounds: 'get-window-max-bounds',
        setWindowBounds: 'set-window-bounds',
        close: 'close',
        screenshot: 'screenshot',
        resize: 'resize',
        generateThumbnail: 'generate-thumbnail',
        bringToFront: 'bring-to-front'
    };
    module.exports = testcafeBinaries;
}

const testcafe = require('testcafe') as typeof TestcafeFactory;

type TryFileResponse = {
    statusCode: number;
    error?: Error;
    contentType?: string;
    data?: Buffer;
};

type AddressInfo = {
    address: string;
    family: string;
    port: number;
};

const tests: string[] = argv.tests && argv.tests.split(' ');
const screenshots: string = argv.screenshots;
const root: string | undefined = argv.root;

let browsers = argv.browser;
if (!browsers || browsers.length === 0) {
    browsers = ['all'];
}
if (!Array.isArray(browsers)) {
    browsers = [browsers];
}

browsers = browsers.map((browser: string) => {
    if (browser.startsWith('bazel:')) {
        const parts = browser.split(':');
        const browserType = parts[1];
        const cmdParts = parts[2].split(' ');

        parts.shift();
        parts.shift();
        parts.shift();

        const binaryPath = path.resolve(path.join(__dirname, 'known_browsers', cmdParts.shift()!));

        return `${browserType}:${binaryPath}${parts.length > 0 ? `:${parts.join(':')}` : ''}${cmdParts.length > 0 ? cmdParts.join(' ') : ''}`;
    }

    return browser;
});

if (!tests || tests.length === 0) {
    throw new Error('No tests specified');
}

if (root) {
    const server = createServer(root);
    const address = server.address();

    if (typeof address == 'string') {
        process.env.E2E_HOST = address;
    } else {
        const port = (address as AddressInfo).port;
        process.env.E2E_HOST = `127.0.0.1:${port}`;
    }

    process.on('beforeExit', () => {
        server.close();
    });
}

testcafe('127.0.0.1').then(async (instance) => {
    const testFiles = tests.map((t) => {
        return path.resolve(path.join('../', t));
    });

    try {
        const runner = instance.createRunner();

        console.log('Running tests...');
        // @ts-expect-error
        const failedCount = await runner
            .screenshots({
                path: path.resolve(screenshots),
                takeOnFails: false,
                thumbnails: false,
            })
            .src(testFiles)
            .browsers(browsers)
            .run({
                browserInitTimeout: 500000,
                skipJsErrors: true,
            });

        if (failedCount > 0) {
            console.log('Tests failed: ' + failedCount);
            process.exit(1);
        }
    } catch (e) {
        console.log(e);
        process.exit(1);
    } finally {
        await instance.close();
        process.exit(0);
    }
}).catch((e) => {
    console.log(e);
    process.exit(1);
});

function createServer(root: string): http.Server {
    return http.createServer(function (req, res) {
        const url = new URL(`http://127.0.0.1` + req.url);

        const index = path.resolve(path.join(root, 'index.html'));
        const pathname = path.resolve(path.join(root, `${url.pathname}`));

        const sendResponse = (response: TryFileResponse) => {
            res.statusCode = response.statusCode;
            if (response.contentType) {
                res.setHeader('Content-type', response.contentType);
            }

            if (response.data) {
                res.end(response.data);
            } else if(response.error) {
                res.end(response.error.message);
            } else {
                res.end();
            }
        }

        tryFile(pathname).then(sendResponse).catch(() => {
            tryFile(index).then(sendResponse).catch(sendResponse);
        })
    }).listen();
}

function tryFile(pathname: string): Promise<TryFileResponse> {
    const ext = path.parse(pathname).ext;
    const mapExtensions: Record<string, string> = {
      '.ico': 'image/x-icon',
      '.html': 'text/html',
      '.js': 'text/javascript',
      '.json': 'application/json',
      '.css': 'text/css',
      '.png': 'image/png',
      '.jpg': 'image/jpeg',
      '.svg': 'image/svg+xml',
    };

    return new Promise((resolve, reject) => {
        fs.access(pathname, fs.constants.R_OK, (err) => {
            if (err) {
                return reject({
                    statusCode: 404,
                    error: new Error('Not found'),
                });
            }

            try {
                const data = fs.readFileSync(pathname);
                resolve({
                    statusCode: 200,
                    contentType: mapExtensions[ext] || 'text/plain',
                    data,
                });
            } catch {
                reject({
                    statusCode: 404,
                    error: new Error('File not found'),
                });
            }
        });
    });
}
