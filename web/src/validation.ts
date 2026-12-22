export function validate(
  email: string,
  password: string,
  confirmation?: string,
) {
  const errors: Record<string, string> = {};
  const address = email.trim();
  if (
    address.length > 254 ||
    !/^[a-z0-9_+%-]+(\.[a-z0-9_+%-]+)*@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/i.test(
      address,
    )
  )
    errors.email = "Digite um e-mail válido.";
  if (!password) errors.password = "Digite sua senha.";
  if (confirmation !== undefined) {
    const length = Array.from(password).length;
    if (length < 15 || length > 128)
      errors.password = "Use de 15 a 128 caracteres.";
    if (confirmation !== password)
      errors.confirmation = "As senhas precisam ser iguais.";
  }
  return errors;
}
