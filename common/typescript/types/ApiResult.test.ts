import ApiResult from './ApiResult';

describe('ApiResult type', () => {
    const okCallback = jest.fn();
    const errCallback = jest.fn();

    beforeEach(() => {
        okCallback.mockClear();
        errCallback.mockClear();
    });

    it('ok result', () => {
        const result = new ApiResult<string>('ok');
        result.ok((value) => okCallback(value));
        result.err((value) => errCallback(value));

        expect(result.getValue()).toEqual('ok');
        expect(result.getError()).toEqual(undefined);
        expect(okCallback).toBeCalledWith('ok');
        expect(okCallback).toBeCalledTimes(1);
        expect(errCallback).toBeCalledTimes(0);
    });

    it('err result', () => {
        const result = new ApiResult<string>(
            undefined,
            new Error('something is not ok'),
        );
        result.ok((value) => okCallback(value));
        result.err((value) => errCallback(value));

        expect(result.getValue()).toEqual(undefined);
        expect(result.getError()).toEqual(new Error('something is not ok'));
        expect(errCallback).toBeCalledWith(new Error('something is not ok'));
        expect(errCallback).toBeCalledTimes(1);
        expect(okCallback).toBeCalledTimes(0);
    });
});
