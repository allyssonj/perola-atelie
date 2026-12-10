import type { Metadata } from "next";
import Link from "next/link";
import { Bow } from "@/components/shared/ornaments";
import { siteConfig } from "@/config/site";

export const metadata: Metadata = {
  title: "Política de privacidade",
  description: `Como a ${siteConfig.name} trata os dados enviados pelo formulário de contato, de acordo com a LGPD.`,
  alternates: { canonical: "/politica-de-privacidade" },
};

const sections = [
  {
    title: "Quem cuida dos seus dados",
    paragraphs: [
      `A ${siteConfig.name}, ateliê de crochê em ${siteConfig.address.city}, ${siteConfig.address.stateName}, é a responsável (controladora) pelos dados enviados por este site.`,
    ],
  },
  {
    title: "Quais dados pedimos",
    paragraphs: [
      "No formulário de contato: seu nome, seu WhatsApp, seu e-mail (opcional), o assunto e a mensagem que você escrever.",
      "Não pedimos CPF, endereço ou dados de pagamento pelo site. O endereço de entrega e o pagamento são combinados depois, na conversa pelo WhatsApp.",
      "Para barrar envios em massa, usamos o endereço IP de quem envia. Guardamos só um código embaralhado dele, que não permite recuperar o endereço.",
    ],
  },
  {
    title: "Para que usamos",
    paragraphs: [
      "Só para responder a sua mensagem, passar valores, prazo e frete e, se você quiser, fechar o pedido. Não enviamos propaganda e não vendemos nem cedemos seus dados.",
      "A base legal é o seu consentimento (art. 7º, I, da Lei 13.709/2018 — LGPD), dado ao marcar a caixa do formulário, e as providências anteriores a uma compra feitas a seu pedido (art. 7º, V).",
    ],
  },
  {
    title: "Carrinho",
    paragraphs: [
      "Os itens do carrinho ficam guardados apenas no seu navegador (armazenamento local) para não se perderem se você fechar a página. Eles não são enviados a nenhum servidor: o pedido só chega até nós quando você toca em “Finalizar pelo WhatsApp”.",
    ],
  },
  {
    title: "Cookies e rastreamento",
    paragraphs: [
      "Este site não usa cookies de publicidade nem ferramentas de rastreamento.",
    ],
  },
  {
    title: "Com quem os dados são compartilhados",
    paragraphs: [
      "Sua mensagem é lida só por quem é da equipe do ateliê. Ela passa pelas empresas que mantêm o site no ar (hospedagem) e o e-mail que nos avisa dela e, quando você escolhe conversar por lá, pelo WhatsApp, que tem política de privacidade própria.",
    ],
  },
  {
    title: "Por quanto tempo guardamos",
    paragraphs: [
      "Pelo tempo necessário para atender o seu contato e o seu pedido. Depois disso, a mensagem é arquivada e, passados 12 meses do envio, apagamos dela tudo o que identifica você (nome, WhatsApp, e-mail e texto), salvo o que a lei obrigar a guardar.",
      "Você pode pedir para apagarmos antes disso.",
    ],
  },
  {
    title: "Seus direitos",
    paragraphs: [
      "Você pode pedir a qualquer momento para saber quais dados temos, corrigir, apagar ou retirar o seu consentimento (art. 18 da LGPD). Basta escrever para o contato abaixo.",
    ],
  },
] as const;

export default function PrivacyPolicyPage() {
  return (
    <article className="bg-polka">
      <div className="mx-auto max-w-3xl px-5 py-16 md:px-8 md:py-24">
        <Bow className="w-20 text-primary" />
        <h1 className="mt-6 text-title">Política de privacidade</h1>
        <p className="mt-4 text-lead text-muted-foreground">
          Explicamos aqui, sem juridiquês, o que acontece com os dados que você
          envia pelo site.
        </p>

        <div className="mt-12 flex flex-col gap-10 rounded-4xl border-2 border-border bg-card p-6 shadow-soft md:p-10">
          {sections.map((section) => (
            <section key={section.title} className="flex flex-col gap-3">
              <h2 className="text-2xl">{section.title}</h2>
              {section.paragraphs.map((paragraph) => (
                <p key={paragraph} className="text-muted-foreground">
                  {paragraph}
                </p>
              ))}
            </section>
          ))}

          <section className="flex flex-col gap-3">
            <h2 className="text-2xl">Fale com a gente</h2>
            <p className="text-muted-foreground">
              Para qualquer pedido sobre os seus dados, escreva para{" "}
              <a
                href={`mailto:${siteConfig.contact.email}`}
                className="text-link"
              >
                {siteConfig.contact.email}
              </a>
              .
            </p>
          </section>
        </div>

        <p className="mt-10">
          <Link href="/" className="text-link">
            Voltar para o início
          </Link>
        </p>
      </div>
    </article>
  );
}
