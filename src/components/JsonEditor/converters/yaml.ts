import * as yaml from 'js-yaml';
import type { FormatConverter } from '../types';

export const yamlConverter: FormatConverter = {
  id: 'yaml',
  name: 'YAML',
  extensions: ['yaml', 'yml'],
  mimeType: 'application/x-yaml',
  canParse: true,
  canStringify: true,
  parse(text) {
    return yaml.load(text);
  },
  stringify(value, opts) {
    return yaml.dump(value, {
      indent: opts?.indent ?? 2,
      lineWidth: 120,
      noRefs: true,
      sortKeys: false,
    });
  },
};
