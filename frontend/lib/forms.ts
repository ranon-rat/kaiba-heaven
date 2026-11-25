import { formValue } from "./dom.js";

export function tagValues(form: HTMLFormElement, name: string, limit: number): string[] {
  const values = formValue(form, name).split(",");
  const tags = [...new Set(values.map((value) => value.trim()).filter(Boolean))];
  if (tags.length > limit) {
    throw new Error(`Use up to ${limit} ${name}.`);
  }
  return tags;
}
