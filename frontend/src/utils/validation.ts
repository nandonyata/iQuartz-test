export function positiveInteger(value: string): string | null {
  const number = Number(value);
  if (!Number.isInteger(number) || number <= 0) return "Enter an integer greater than 0.";
  return null;
}
