import { randomInt } from "node:crypto";

/**
 * IP aleatório (faixa de documentação 198.51.0.0/16). O limite de envios da API é
 * por IP, então cada rodada e cada teste que mexe nele usa o seu para não
 * contaminar os outros.
 */
export function randomVisitorIp(): string {
  return `198.51.${randomInt(0, 256)}.${randomInt(1, 255)}`;
}
