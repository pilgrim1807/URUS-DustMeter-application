const fs = require('fs');

const prefix = [
    '// @patched by ts_proto_library rule',
    'import _ from "@protobuf-ts/runtime/build/types";',
];

process.argv.slice(2).forEach(file => {
    if (fs.existsSync(file)) {
        // add types import, see https://github.com/bazelbuild/rules_nodejs/issues/1013
        const content = fs.readFileSync(file, 'utf8');
        fs.writeFileSync(file, prefix.join('\n') + '\n' + content, 'utf8');
    } else {
        // write empty file if it was not generated
        fs.writeFileSync(file, '', 'utf8');
    }
});
