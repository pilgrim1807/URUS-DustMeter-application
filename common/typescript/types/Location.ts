export class LocationNotProvided extends Error {}
export class LatitudeOutOfRange extends Error {}
export class LongitudeOutOfRange extends Error {}

export default class Location {
    public lat!: number;
    public long!: number;

    constructor(lat: number, long: number) {
        this.lat = lat;
        this.long = long;
        this.validate();
    }

    static create(lat?: number, long?: number): Location | Error {
        if (typeof lat !== 'number' || typeof long !== 'number') {
            return new LocationNotProvided(
                'latitude or longitude is not provided'
            );
        }

        try {
            return new Location(lat, long);
        } catch (e) {
            return e as Error;
        }
    }

    private validate(): void {
        if (this.lat < -90 || this.lat > 90) {
            throw new LatitudeOutOfRange(
                'latitude is out of range'
            );
        }

        if (this.long < -180 || this.long > 180) {
            throw new LongitudeOutOfRange(
                'longitude is out of range'
            );
        }
    }
}
