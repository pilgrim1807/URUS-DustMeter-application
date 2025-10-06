export default class UTCDate {
    constructor(
        public year: number,
        public month: number,
        public day: number,
    ) {}

    get isoString(): string {
        const month = String(this.month).padStart(2, '0');
        const day = String(this.day).padStart(2, '0');

        return `${this.year}-${month}-${day}T00:00:00.000Z`;
    }

    public asDate(): Date {
        return new Date(this.isoString);
    }

    public isValid(): boolean {
        if (this.year < 1970) {
            return false;
        }

        if (this.month === 0 || this.month > 12) {
            return false;
        }

        const monthLength = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
        if(this.year % 400 == 0 || (this.year % 100 != 0 && this.year % 4 == 0)) {
            monthLength[1] = 29;
        }

        return this.day > 0 && this.day <= monthLength[this.month - 1];
    }
}
