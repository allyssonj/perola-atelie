import type { components } from "@perola-atelie/api-client";

type Schemas = components["schemas"];

const dateTime = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "short",
  timeStyle: "short",
  timeZone: "America/Belem",
});

export function formatDateTime(value: string | null | undefined): string {
  return value ? dateTime.format(new Date(value)) : "—";
}

/** Hoje no fuso da loja, no formato do campo de data. */
export function todayISO(now = new Date()): string {
  return new Intl.DateTimeFormat("en-CA", { timeZone: "America/Belem" }).format(
    now,
  );
}

export function formatPhone(digits: string): string {
  const match = digits.match(/^(\d{2})(\d{4,5})(\d{4})$/);
  return match ? `(${match[1]}) ${match[2]}-${match[3]}` : digits;
}

/** CPF ou CNPJ com máscara; devolve como veio se não tiver o tamanho certo. */
export function formatDocument(value: string): string {
  if (value.length === 11) {
    return value.replace(/^(.{3})(.{3})(.{3})(.{2})$/, "$1.$2.$3-$4");
  }
  return value.replace(/^(.{2})(.{3})(.{3})(.{4})(.{2})$/, "$1.$2.$3/$4-$5");
}

export function formatZip(digits: string): string {
  return digits.replace(/^(\d{5})(\d{3})$/, "$1-$2");
}

export const documentTypeLabels: Record<Schemas["DocumentType"], string> = {
  cpf: "CPF",
  cnpj: "CNPJ",
};

export const STATES =
  "AC AL AP AM BA CE DF ES GO MA MT MS MG PA PB PR PE PI RJ RN RS RO RR SC SP SE TO".split(
    " ",
  );

/** Abre a conversa no WhatsApp já cumprimentando pelo nome. */
export function whatsappLink(phone: string, name: string): string {
  const text = `Olá, ${name.split(" ")[0]}! Aqui é da Pérola Ateliê, sobre a sua mensagem no site.`;
  return `https://wa.me/55${phone}?text=${encodeURIComponent(text)}`;
}

export const messageStatusLabels: Record<
  Schemas["ContactMessageStatus"],
  string
> = {
  new: "Nova",
  read: "Lida",
  answered: "Respondida",
  archived: "Arquivada",
};

export const interestLabels: Record<Schemas["ContactInterest"], string> = {
  kit: "Kit sousplat + xícara",
  avulso: "Sousplat avulso",
  personalizado: "Encomenda personalizada",
  outro: "Outro assunto",
};

export const userStatusLabels: Record<Schemas["UserStatus"], string> = {
  pending: "Convite pendente",
  active: "Ativo",
  inactive: "Inativo",
};

export const roleStatusLabels: Record<Schemas["RoleStatus"], string> = {
  active: "Ativa",
  inactive: "Inativa",
};

const money = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

export function formatMoney(cents: number | null | undefined): string {
  return cents == null ? "Sob consulta" : money.format(cents / 100);
}

/** Centavos no formato do campo de preço ("129,90"). */
export function moneyInput(cents: number | null | undefined): string {
  return cents == null ? "" : (cents / 100).toFixed(2).replace(".", ",");
}

/** "1.299,90", "129.9" ou "129" em centavos; `null` quando não é um preço. */
export function parseMoney(text: string): number | null {
  let value = text.replace(/R\$|\s/g, "");
  if (value.includes(",")) value = value.replaceAll(".", "").replace(",", ".");
  return /^\d{1,7}(\.\d{1,2})?$/.test(value)
    ? Math.round(Number(value) * 100)
    : null;
}

export const productStatusLabels: Record<Schemas["ProductStatus"], string> = {
  draft: "Rascunho",
  active: "Ativo",
  inactive: "Inativo",
};

export const productKindLabels: Record<Schemas["ProductKind"], string> = {
  kit: "Kit",
  avulso: "Avulso",
};

export const attributeTypeLabels: Record<Schemas["AttributeType"], string> = {
  select: "Lista de opções",
  text: "Texto",
  number: "Número",
};

export const recordStatusLabels: Record<Schemas["RecordStatus"], string> = {
  active: "Ativo",
  inactive: "Inativo",
};

export const yesNoLabels = { true: "Sim", false: "Não" };

export const actionLabels: Record<string, string> = {
  "auth.login": "Entrou",
  "auth.login_failed": "Falha de login",
  "auth.logout": "Saiu",
  "auth.session_revoked": "Encerrou uma sessão",
  "auth.password_reset_requested": "Pediu redefinição de senha",
  "auth.password_reset": "Redefiniu a senha",
  "auth.password_changed": "Trocou a senha",
  "auth.invite_accepted": "Aceitou o convite",
  "auth.2fa_enabled": "Ligou o 2FA",
  "auth.2fa_disabled": "Desligou o 2FA",
  "auth.recovery_codes_regenerated": "Gerou códigos de recuperação",
  "user.create": "Criou usuário",
  "user.update": "Editou usuário",
  "user.delete": "Excluiu usuário",
  "user.invite_resent": "Reenviou convite",
  "user.2fa_reset": "Resetou o 2FA de usuário",
  "user.sessions_revoked": "Encerrou sessões de usuário",
  "role.create": "Criou role",
  "role.update": "Editou role",
  "role.delete": "Excluiu role",
  "contact_message.update": "Tratou mensagem",
  "contact_message.delete": "Excluiu mensagem",
  "attribute.create": "Criou atributo",
  "attribute.update": "Editou atributo",
  "attribute.delete": "Excluiu atributo",
  "product.create": "Criou produto",
  "product.update": "Editou produto",
  "product.delete": "Excluiu produto",
  "product.publish": "Publicou produto",
  "product.unpublish": "Tirou produto do site",
  "product.image_add": "Enviou foto",
  "product.image_delete": "Excluiu foto",
  "product.images_update": "Organizou fotos",
  "supplier.create": "Criou fornecedor",
  "supplier.update": "Editou fornecedor",
  "supplier.delete": "Excluiu fornecedor",
  "stock_movement.create": "Registrou movimentação",
  "stock_movement.reverse": "Estornou movimentação",
  "stock_movement.update": "Editou observações de movimentação",
  "admin.seed": "Seed do super admin (terminal)",
  "admin.reset_access": "Recuperou acesso (terminal)",
};

export const entityLabels: Record<string, string> = {
  user: "Usuário",
  role: "Role",
  contact_message: "Mensagem",
  product: "Produto",
  attribute: "Atributo",
  supplier: "Fornecedor",
  stock_movement: "Movimentação",
};

export const fieldLabels: Record<string, string> = {
  name: "Nome",
  email: "E-mail",
  status: "Situação",
  roles: "Roles",
  label: "Nome",
  slug: "Identificador",
  description: "Descrição",
  require2fa: "Exige 2FA",
  permissions: "Permissões",
  notes: "Anotação",
  kind: "Tipo",
  summary: "Resumo",
  includes: "O que acompanha",
  priceCents: "Preço (centavos)",
  madeToOrder: "Sob encomenda",
  trackStock: "Controla estoque",
  position: "Ordem",
  attributes: "Atributos",
  variants: "Variações",
  images: "Fotos",
  published: "Publicado",
  inputType: "Tipo",
  isVariant: "Gera variação",
  options: "Opções",
  legalName: "Razão social ou nome",
  tradeName: "Nome fantasia",
  document: "CPF/CNPJ",
  contactName: "Contato",
  phone: "Telefone",
  city: "Cidade",
  state: "UF",
  number: "Número",
  type: "Tipo",
  reason: "Motivo",
  items: "Itens",
  reversal: "Nº do estorno",
};

export const labelOf = (map: Record<string, string>, key: string) =>
  map[key] ?? key;

export const optionsOf = (map: Record<string, string>) =>
  Object.entries(map).map(([value, label]) => ({ value, label }));
