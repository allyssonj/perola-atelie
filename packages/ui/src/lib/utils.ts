import { createCn } from "cn/config";

// Os tamanhos de texto da marca (tokens.css) precisam ser declarados: sem isso o
// `cn` lê `text-small` como cor e descarta `text-primary-foreground` e afins.
export const cn = createCn({
  extend: {
    classGroups: {
      "font-size": [
        { text: ["display", "title", "lead", "body", "small", "eyebrow"] },
      ],
    },
  },
});
