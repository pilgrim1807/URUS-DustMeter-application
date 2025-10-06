import UUID from './UUID';

describe('UUID model', () => {
  it('valid uuid', () => {
    const uuid = new UUID('1e86ff25-fd1c-4c99-85a3-00ec1d67e5e0');
    expect(uuid.valueOf()).toEqual('1e86ff25-fd1c-4c99-85a3-00ec1d67e5e0');
  });

  it('invalid uuid throw error', () => {
    expect(() => new UUID('1e86ff25-fd1c!')).toThrow(new Error('wrong uuid format: 1e86ff25-fd1c!'));
  });

  it('nil uuid does not throw error', () => {
    expect(() => new UUID('00000000-0000-0000-0000-000000000000')).not.toThrow(new Error('wrong uuid format: 00000000-0000-0000-0000-000000000000'));
  });

  it('check for nil uuid', () => {
    const notNilUUID = new UUID('1e86ff25-fd1c-4c99-85a3-00ec1d67e5e0');
    expect(notNilUUID.isNil()).toEqual(false);

    const nilUUID = new UUID('00000000-0000-0000-0000-000000000000');
    expect(nilUUID.isNil()).toEqual(true);
  });
});
