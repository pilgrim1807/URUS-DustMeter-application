import looksSame from 'looks-same';
import path from 'path';
import fs from 'fs';

enum ScreenshotType {
    BASE = 'base',
    ACTUAL = 'actual',
    DIFF = 'diff',
}

type VisualRegressionOptions = {
    base?: string;
    name: string;
    threshold?: number;
    element?: string | Selector | NodeSnapshot | SelectorPromise | ((...args: any[]) => Node | Node[] | NodeList | HTMLCollection);
    elementOptions?: TakeElementScreenshotOptions;
};

interface TestControllerT extends TestController {
    testRun: {
        opts: {
            screenshotPath: string;
            screenshots: {
                path: string;
            };
        }
    };
}

const processArgv = require('minimist')(process.argv.slice(2));
const extraArgv = require('minimist')(String(process.env.EXTRA_OPTIONS).split(' '));
const argv = {...processArgv, ...extraArgv};
const takeScreenshots = !!argv['take-screenshots'];
const exportScreenshots = argv['export-screenshots'];
const defaultThreshold = 0.5; // 0.5% by default for aliasing issues

const doVisualRegression = async (
    t: TestController,
    options: VisualRegressionOptions,
) => {
    const testInstance = t as TestControllerT;
    const screenshotsDir = testInstance.testRun.opts.screenshotPath || (testInstance.testRun.opts.screenshots || {}).path;
    const browser = testInstance.browser.name.toLowerCase();
    const os = testInstance.browser.os.name.toLowerCase();

    if (!options.threshold) {
        options.threshold = defaultThreshold;
    }

    const baseScreenshot = options.base || options.name;
    const baseScreenshotName = getScreenshotName(baseScreenshot, ScreenshotType.BASE, browser, os);
    const actualScreenshotName = getScreenshotName(options.name, ScreenshotType.ACTUAL, browser, os);
    const diffScreenshotName = getScreenshotName(options.name, ScreenshotType.DIFF, browser, os);

    const baseScreenshotPath = getScreenshotPath(screenshotsDir, baseScreenshotName);
    const actualScreenshotPath = getScreenshotPath(screenshotsDir, actualScreenshotName);
    const diffScreenshotPath = getScreenshotPath(screenshotsDir, diffScreenshotName);

    if (options.element) {
        await t.takeElementScreenshot(options.element, actualScreenshotName, options.elementOptions);
    } else {
        await t.takeScreenshot(actualScreenshotName);
    }

    const actualScreenshotStat = fs.statSync(actualScreenshotPath, { throwIfNoEntry: false });
    const baseScreenshotStat = fs.statSync(baseScreenshotPath, { throwIfNoEntry: false });

    if (!actualScreenshotStat || !actualScreenshotStat.isFile()) {
        throw new Error(
            `Actual screenshot is not taken: ${options.name}`
        );
    }

    if ((!baseScreenshotStat || !baseScreenshotStat.isFile()) && !takeScreenshots) {
        throw new Error(
            `Base screenshot is not taken: ${options.name}, ` +
            `please run tests with "--test_output=all --test_arg=--take-screenshots" ` +
            `or "bazel build //path/to/your:test_container_screenshots" ` +
            `if you want to generate screenshots for linux ` +
            `and copy generated base screenshot to source directory`
        );
    } else if(!baseScreenshotStat || !baseScreenshotStat.isFile()) {
        if (options.element) {
            await t.takeElementScreenshot(options.element, baseScreenshotName, options.elementOptions);
        } else {
            await t.takeScreenshot(baseScreenshotName);
        }

        console.log(
            `Base screenshot for ${options.name}: ${baseScreenshotPath}\n` +
            `please copy this file to your screenshots source directory`
        );

        if (exportScreenshots && typeof exportScreenshots === 'string') {
            const exportScreenshotsDir = path.resolve(exportScreenshots);
            const exportScreenshotPath = path.resolve(
                path.join(exportScreenshotsDir, path.basename(baseScreenshotPath))
            );

            if (!fs.existsSync(exportScreenshotsDir)){
                fs.mkdirSync(exportScreenshotsDir, { recursive: true });
            }
            fs.copyFileSync(baseScreenshotPath, exportScreenshotPath);
        }
    }

    try {
        await compareScreenshots(
            options.name,
            baseScreenshotPath,
            actualScreenshotPath,
            diffScreenshotPath,
            options.threshold,
        );
    } catch (e) {
        throw e;
    }
};

const compareScreenshots = (
    testName: string,
    baseScreenshotPath: string,
    actualScreenshotPath: string,
    diffScreenshotPath: string,
    threshold: number,
): Promise<void> => {
    return new Promise((resolve, reject) => {
        const diffOptions = {
            tolerance: threshold,
            ignoreAntialiasing: true,
            antialiasingTolerance: 3,
            ignoreCaret: true,
        };

        looksSame(baseScreenshotPath, actualScreenshotPath, diffOptions, async (error, { equal }) => {
            if (error) {
                reject(error);
                return;
            }

            if (!equal) {
                looksSame.createDiff({
                    ...diffOptions,
                    reference: baseScreenshotPath,
                    current: actualScreenshotPath,
                    diff: diffScreenshotPath,
                    highlightColor: '#ff00ff',
                }, () => {
                    // fail test
                    reject(new Error(
                        `Visual mismatch detected in test: ${testName}, ` +
                        `take a look at diff: ${diffScreenshotPath}`
                    ));
                });
            } else {
                resolve();
            }
        });
    });
};

const getScreenshotName = (name: string, type: ScreenshotType, browser: string, os: string): string => {
    const screenshotNameParts = [name, type, browser, os];
    return path.join(
        `${screenshotNameParts.join('-')}.png`
    ).normalize();
}

const getScreenshotPath = (dir: string, filename: string): string => {
    return path.resolve(path.join(
        dir,
        filename,
    ));
};

export default doVisualRegression;
