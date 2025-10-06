/**
 * Encrypts a given plain text using the XOR encryption algorithm.
 *
 * @remarks
 * This function takes the plain text and a key as input and performs XOR encryption on each character
 * of the plain text with the corresponding character of the key. If the key is shorter than the plain text,
 * it will be reused in a cyclic manner.
 *
 * @param plainInput - The plain text that needs to be encrypted.
 * @param key - The key used for encryption. It should be a string containing one or more characters.
 * @returns The encrypted output as a string.
 *
 * @public
 */
export const xorEncrypt = (plainInput: string, key: string): string => {
  let encodedOutput = '';
  const length = plainInput.length;

  for (let i = 0; i < length; i++) {
    encodedOutput += String.fromCharCode(plainInput.charCodeAt(i) ^ key.charCodeAt(Math.floor(i % key.length)));
  }

  return encodedOutput;
}

/**
 * Decrypts a given XOR-encrypted text using the provided key.
 *
 * @remarks
 * This function takes the XOR-encrypted text and a key as input and performs XOR decryption on each character
 * of the encoded text with the corresponding character of the key. If the key is shorter than the encoded text,
 * it will be reused in a cyclic manner.
 *
 * @param encodedInput - The XOR-encrypted text that needs to be decrypted.
 * @param key - The key used for decryption. It should be a string containing one or more characters.
 * @returns The decrypted output as a string.
 *
 * @public
 */
export const xorDecrypt = (encodedInput: string, key: string): string => {
  let decodedOutput = '';
  const length = encodedInput.length;

  for (let i = 0; i < length; i++) {
    decodedOutput += String.fromCharCode(encodedInput.charCodeAt(i) ^ key.charCodeAt(Math.floor(i % key.length)));
  }

  return decodedOutput;
};
