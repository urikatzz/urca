/** The kind of a file as its name gives it, such as PDF. Empty when there is none. */
export function extensionOf(name: string): string {
  return /[^.]\.([\p{L}\p{N}]{1,8})$/u.exec(name)?.[1]!.toUpperCase() ?? ''
}
