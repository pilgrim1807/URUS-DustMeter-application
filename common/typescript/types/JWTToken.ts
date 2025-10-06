interface DecodedJWT {
    exp?: number;
}

interface JWTHeader {
    alg: string;
    typ: 'JWT';
}

export class InvalidJwtError extends Error {}

export default class JWTToken<I extends DecodedJWT> {
    private b64u: string = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
    private b64pad: string = '=';
    private decoded?: I;

    constructor(public token: string) {
        this.decoded = this.decodeToken(token);
    }

    public toObject(): I {
        return this.decoded!;
    }

    public isExpired(): boolean {
        const currentDate = new Date(Date.now());
        const expirationDate = this.getTokenExpirationDate(this.token);
        if (!expirationDate) {
            return false;
        }

        return currentDate.getTime() > expirationDate.getTime();
    }

    private decodeToken(token: string): I {
        const parts = token.split('.');

        if (parts.length !== 3) {
            throw new InvalidJwtError('JWT must have 3 parts');
        }

        if (parts.includes('')) {
            throw new InvalidJwtError('JWT parts must not be empty');
        }

        const decoded = this.base64Decode(this.base64urlPrepare(parts[1]));
        const header = this.base64Decode(this.base64urlPrepare(parts[0]));
        const parsedHeader = JSON.parse(header) as JWTHeader;

        if (typeof parsedHeader !== 'object') {
            throw new InvalidJwtError('Cannot parse token header');
        }

        if (!parsedHeader.hasOwnProperty('alg')) {
            throw new InvalidJwtError('Token has none algorithm');
        }

        return JSON.parse(decoded) as I;
    }

    private getTokenExpirationDate(token: string): Date | null {
        const decoded = this.decodeToken(token);

        if (typeof decoded.exp === 'undefined') {
            return null;
        }

        const date = new Date(0);
        date.setUTCSeconds(decoded.exp);

        return date;
    }

    private base64urlPrepare(token: string): string {
        let output = token.replace(/-/g, '+').replace(/_/g, '/');

        switch (output.length % 4) {
            case 0:
                break;
            case 2:
                output += '==';
                break;
            case 3:
                output += '=';
                break;
            default:
                throw new Error('Illegal base64url string!');
        }

        return output;
    }

    private base64_charIndex(c: string): number {
        if (c === '+') {
            return 62;
        }

        if (c === '/') {
            return 63;
        }

        return this.b64u.indexOf(c);
    }

    private base64Decode(data: string): string {
        let dst = '';
        let a;
        let b;
        let c;
        let d;
        const len = data.length;

        for (let i = 0; i < len - 3; i += 4) {
            a = this.base64_charIndex(data.charAt(i + 0));
            b = this.base64_charIndex(data.charAt(i + 1));
            c = this.base64_charIndex(data.charAt(i + 2));
            d = this.base64_charIndex(data.charAt(i + 3));
            dst += String.fromCharCode((a << 2) | b >>> 4);

            if (data.charAt(i + 2) !== this.b64pad) {
                dst += String.fromCharCode(((b << 4) & 0xF0) | ((c >>> 2) & 0x0F));
            }

            if (data.charAt(i + 3) !== this.b64pad) {
                dst += String.fromCharCode(((c << 6) & 0xC0) | d);
            }
        }

        return decodeURIComponent(dst);
    }
}
