'use strict';

import * as Proto from '@common/protobuf/types';

export class MalformedLocation extends Error {}
export class LatitudeOutOfRange extends Error {}
export class LongitudeOutOfRange extends Error {}

export class Location {
    private lat: number;
    private long: number;

    constructor(lat: number, long: number) {
        this.lat = lat;
        this.long = long;
        this.validate();
    }

    get latitude(): number {
        return this.lat;
    }

    get longitude(): number {
        return this.long;
    }

    public toString(): string {
        return `${this.lat.toString()},${this.long.toString()}`;
    }

    public static fromString(v: string): Location {
        const pairs = v.split(',');
        if (pairs.length !== 2) {
            throw new MalformedLocation(`malformed string: ${v}`);
        }

        const lat = parseFloat(pairs[0]);
        const long = parseFloat(pairs[1]);

        if (isNaN(lat) || isNaN(long)) {
            throw new MalformedLocation(`could not parse NaN: ${v}`);
        }

        return new Location(lat, long);
    }

    public toProto(): Proto.Location {
        return Proto.Location.create({
            lat: this.lat,
            long: this.long,
        });
    }

    public static fromProto(l: Proto.Location): Location {
        return new Location(l.lat, l.long);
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
};

export default Location;
