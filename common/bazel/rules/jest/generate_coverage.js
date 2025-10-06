const path = require('path');
const fs = require('fs');

const delimeter = '\nend_of_record\n';

const coverageManifest = process.env.COVERAGE_MANIFEST;
const coverageDir = process.env.JEST_COVERAGE_DIR;
const coverageOutput = process.env.COVERAGE_OUTPUT_FILE;

if (!coverageManifest || !coverageDir || !coverageOutput) {
    return;
}

const allowFiles = fs.readFileSync(coverageManifest, 'utf8').split('\n').filter((f) => !!f);

const inputFile = path.join(coverageDir, 'lcov.info');
const inputFileContents = fs.readFileSync(inputFile, 'utf8');

const lcovParts = inputFileContents.split(delimeter).filter((part) => {
    return allowFiles.some((v) => part.indexOf(v) >= 0);
}).map((part) => {
    return part.replace('SF:../../../', 'SF:');
});

fs.writeFileSync(coverageOutput, '');

const output = fs.createWriteStream(coverageOutput);
for (part of lcovParts) {
    output.write(part + delimeter);
}
