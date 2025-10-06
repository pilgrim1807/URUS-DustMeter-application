import { MiddlewareDispatcher } from './middleware';

describe('middleware', () => {
  it('should correct behavior', async () => {
    const context = { a: 1 };
    const mw1 = jest.fn(async (context, next) => {
      next();
    });
    const mw2 = jest.fn(async (context, next) => {
      next();
    });
    const dispatcher = new MiddlewareDispatcher();
    dispatcher.use(mw1);
    dispatcher.use(mw2);
    await dispatcher.dispatch(context);
    expect(mw1).toBeCalledWith(context, expect.any(Function));
    expect(mw2).toBeCalledWith(context, expect.any(Function));
    expect(mw1).toHaveBeenCalledTimes(1);
    expect(mw2).toHaveBeenCalledTimes(1);
  });
});
