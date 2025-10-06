import Location from './Location';
import { Location as LocationProto } from '@common/protobuf/types';

describe('Location model', () => {
    it('valid location', () => {
        const location = new Location(55.767034, 37.674612);
        expect(location.toString()).toEqual('55.767034,37.674612');

        const locationZeroPrecision = new Location(55.0, 37.0);
        expect(locationZeroPrecision.toString()).toEqual('55,37');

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

    it('convert from and to string', () => {
        const locationString = '55.767034,37.674612';

        const location = Location.fromString(locationString);
        expect(location.latitude).toBeCloseTo(55.767034);
        expect(location.longitude).toBeCloseTo(37.674612);

        expect(location.toString()).toEqual(locationString);
    });

    it('convert from and to proto', () => {
        const locationProto = LocationProto.create({
            lat: 55.767034,
            long: 37.674612,
        });

        const location = Location.fromProto(locationProto);
        expect(location.latitude).toBeCloseTo(55.767034);
        expect(location.longitude).toBeCloseTo(37.674612);

        expect(location.toProto()).toEqual(locationProto);
    });
});
