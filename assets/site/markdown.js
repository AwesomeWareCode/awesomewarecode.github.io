import { Marked, Renderer } from "/assets/vendor/markdown.esm.js";

const isRelative = (url) => /^(?:$|#|\/(?!\/)|\.\.?\/)/.test(url);

const marked = new Marked({
  tokenizer: {
    html(source) {
      if (/^<\/?(?:span|center|a|img|br)\b/i.test(source)) {
        return undefined;
      } else {
        return false;
      }
    },
  },
  renderer: {
    link(token) {
      const link = Renderer.prototype.link.call(this, token);
      if (isRelative(token.href)) {
        return link;
      } else {
        return link.replace("<a ", `<a target="_blank" `);
      }
    },
  },
});

export const renderMarkdown = (source) => marked.parse(source);
