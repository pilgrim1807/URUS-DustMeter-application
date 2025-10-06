import { Event } from './Event';

describe('Event', () => {
  it('Describe functions & call with message params', () => {
    const event = new Event<string>();
    const messageFn1 = jest.fn();
    const messageFn2 = jest.fn();

    event.subscribe(messageFn1);
    event.subscribe(messageFn2);

    event.emit('success');
    event.emit('error');

    expect(messageFn1).toBeCalledTimes(2);
    expect(messageFn2).toBeCalledTimes(2);

    expect(messageFn1).toHaveBeenNthCalledWith(1, 'success');
    expect(messageFn1).toHaveBeenNthCalledWith(2, 'error');

    expect(messageFn2).toHaveBeenNthCalledWith(1, 'success');
    expect(messageFn2).toHaveBeenNthCalledWith(2, 'error');
  });
});
