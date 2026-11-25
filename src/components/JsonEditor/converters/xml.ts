import { XMLParser } from 'fast-xml-parser';
import XMLBuilder from 'fast-xml-builder';
import type { FormatConverter } from '../types';

const parser = new XMLParser({
  ignoreAttributes: false,
  attributeNamePrefix: '@_',
  trimValues: true,
  parseTagValue: true,
  parseAttributeValue: true,
});

const builder = new XMLBuilder({
  ignoreAttributes: false,
  attributeNamePrefix: '@_',
  format: true,
  indentBy: '  ',
});

export const xmlConverter: FormatConverter = {
  id: 'xml',
  name: 'XML',
  extensions: ['xml'],
  mimeType: 'application/xml',
  canParse: true,
  canStringify: true,
  parse(text) {
    return parser.parse(text);
  },
  stringify(value) {
    return builder.build(value);
  },
};
