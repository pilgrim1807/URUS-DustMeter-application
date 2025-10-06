import { Selector } from 'testcafe';
import visualRegression from '@common/bazel/rules/testcafe/plugins/visual_regression';

fixture `Testcafe visual regression plugin`
    .page `http://${process.env.E2E_HOST}`
    .beforeEach(async (t) => {
        await t.resizeWindow(350, 50)
    });

test('positive case: base and actual images are equal', async t => {
    await t.navigateTo('test-positive.html');
    await visualRegression(t, {
        base: 'full-page',
        name: 'positive-case-1',
    });
});

test('positive case: base and actual images are not equal, but we allow it with threshold', async t => {
    await t.navigateTo('test-positive.html');
    await visualRegression(t, {
        base: 'full-page',
        name: 'positive-case-2',
        threshold: 5, // 5% difference is ok
    });
});

test('positive case: base and actual element are equal', async t => {
    await t.navigateTo('test-positive.html');
    const element = Selector('button');

    await visualRegression(t, {
        base: 'element',
        name: 'positive-case-3',
        element: element,
    });
});

test('negative case: base and actual images are not equal', async t => {
    await t.navigateTo('test-negative.html');
    let error!: Error;

    try {
        await visualRegression(t, {
            base: 'full-page',
            name: 'negative-case-1',
        })
    } catch (e) {
        error = e as Error;
    }

    await t.expect(error instanceof Error).eql(true);
});

test('negative case: base and actual element are not equal', async t => {
    await t.navigateTo('test-negative.html');
    const element = Selector('button');
    let error!: Error;

    try {
        await visualRegression(t, {
            base: 'element',
            name: 'negative-case-2',
            element: element,
        });
    } catch (e) {
        error = e as Error;
    }

    await t.expect(error instanceof Error).eql(true);
});
