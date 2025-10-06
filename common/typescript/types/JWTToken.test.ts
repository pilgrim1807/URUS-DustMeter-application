import JWTToken, { InvalidJwtError } from './JWTToken';

describe('JWTToken type', () => {
    function mkJwtToken(header: string | object, payload: string | object): string {
        const encode = (str: string): string => {
            let encodedSource = btoa(str);
            encodedSource = encodedSource.replace(/=+$/, '');
            encodedSource = encodedSource.replace(/\+/g, '-');
            encodedSource = encodedSource.replace(/\//g, '_');
            return encodedSource;
        };

        const base64Header = encode(JSON.stringify(header));
        const base64Payload = encode(JSON.stringify(payload));
        return [base64Header, base64Payload, 'EbGI2okeruQBUCXzhRLIpREgY7rlYM1dkJbyEqI-x_0'].join('.');
    }

    it('decode token', () => {
        const token = new JWTToken(mkJwtToken({
            alg: 'HS256',
            typ: 'JWT'
        }, {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: 1611451200
        }));

        expect(token.toObject()).toEqual(expect.objectContaining({
            name: 'John Doe',
            exp: 1611451200,
        }));
    });

    it('token expired', () => {
        const dateNowSpy: jest.SpyInstance = jest.spyOn(Date, 'now').mockImplementation(() => {
            return new Date('2022-12-20T00:00:30.000Z').getTime()
        });

        const token = new JWTToken(mkJwtToken({
            alg: 'HS256',
            typ: 'JWT'
        }, {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: new Date('2021-12-20T00:00:00.000Z').getTime() / 1000,
        }));
        expect(token.isExpired()).toEqual(true);

        dateNowSpy.mockClear();
    });

    it('token not expired', () => {
        const dateNowSpy: jest.SpyInstance = jest.spyOn(Date, 'now').mockImplementation(() => {
            return new Date('2020-12-20T00:00:30.000Z').getTime()
        });

        const token = new JWTToken(mkJwtToken({
            alg: 'HS256',
            typ: 'JWT'
        }, {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: new Date('2021-12-20T00:00:00.000Z').getTime() / 1000,
        }));
        expect(token.isExpired()).toEqual(false);

        dateNowSpy.mockClear();
    });

    it('decode token: wrong parts', () => {
        const token = mkJwtToken({
            alg: 'HS256',
            typ: 'JWT'
        }, {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: new Date('2021-12-20T00:00:00.000Z').getTime() / 1000,
        });

        expect(() => new JWTToken(`${token}.123`)).toThrow(new InvalidJwtError('JWT must have 3 parts'));
    });

    it('empty part', () => {
        expect(() => new JWTToken('..')).toThrow(new InvalidJwtError('JWT parts must not be empty'));
        expect(() => new JWTToken('====..')).toThrow(new InvalidJwtError('JWT parts must not be empty'));
        expect(() => new JWTToken('.====.')).toThrow(new InvalidJwtError('JWT parts must not be empty'));
        expect(() => new JWTToken('..====')).toThrow(new InvalidJwtError('JWT parts must not be empty'));
    });

    it('invalid header type jwt', () => {
        expect(() => new JWTToken(mkJwtToken('wrong header :)', {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: new Date('2021-12-20T00:00:00.000Z').getTime() / 1000,
        }))).toThrow(new InvalidJwtError('Cannot parse token header'));
    });

    it('no alg in header', () => {
        expect(() => new JWTToken(mkJwtToken({
            typ: 'JWT'
        }, {
            sub: '1234567890',
            name: 'John Doe',
            iat: 1516239022,
            exp: new Date('2021-12-20T00:00:00.000Z').getTime() / 1000,
        }))).toThrow(new InvalidJwtError('Token has none algorithm'));
    });
});
