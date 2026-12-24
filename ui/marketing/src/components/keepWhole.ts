export interface TextPart {
  text: string;
  whole: boolean;
}

export function keepWhole(text: string): TextPart[] {
  return text
    .split(/(\S*[-/]\S*)/)
    .filter(part => part !== '')
    .map(part => ({ text: part, whole: /\S*[-/]\S*/.test(part) && !/\s/.test(part) }));
}
