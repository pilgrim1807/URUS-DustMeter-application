import Location from './Location';

describe('Location model', () => {
  it('valid location', () => {
    const location = new Location(55.767034, 37.674612);
    expect(location.lat).toBeCloseTo(55.767034);
    expect(location.long).toBeCloseTo(37.674612);

    expect(() => new Location(-90, -180)).not.toThrow();
    expect(() => new Location(-90, 180)).not.toThrow();
    expect(() => new Location(90, 180)).not.toThrow();
    expect(() => new Location(90, -180)).not.toThrow();
  });

  it('invalid latitude', () => {
    expect(() => new Location(-91.01, 180)).toThrow(new Error('latitude is out of range'));
    expect(() => new Location(91.01, 180)).toThrow(new Error('latitude is out of range'));
  });

  it('invalid longitude', () => {
    expect(() => new Location(90, -180.01)).toThrow(new Error('longitude is out of range'));
    expect(() => new Location(90, 180.01)).toThrow(new Error('longitude is out of range'));
  });
});
