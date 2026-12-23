# Alternatives

Checked on December 23, 2026, from each project's documentation. For alcatraz and wuming, we also read the CNPJ code. We did not run any of them or compare accuracy: measure with [your own texts](accuracy.md#measure-it-on-your-texts). These projects change quickly, so check their pages.

This project fits if you want to replace Brazilian data, including names and addresses, with rules and no trained model, and restore the answer, from Go or through a [local proxy](proxy.md). Another one may serve you better:

## Made for Brazilian data

- [sentinela-lgpd](https://github.com/ricardofrugoni/sentinela-lgpd) (C++): the closest to this one, with a command line tool, a proxy and streaming. **Choose it** if you prefer a small trained model for names and addresses, or need to keep the original values in a file encrypted with a password.
- [redactbr](https://github.com/GuilhermeMikin/redactbr) (Go): CPF, CNPJ, including alphanumeric, and e-mail, with reversal and streaming. **Choose it** if those three are enough and you want a smaller library with random tokens.
- [tarja](https://pypi.org/project/tarja/) (Python): 17 kinds of identifiers, including court case numbers and the CNS health card, with reversal. Does not detect names, addresses or e-mail. **Choose it** if you work in Python with structured documents.
- [pii-tokens](https://github.com/oLucasAguilar/pii-tokens) (Claude Code plugin): CPF, CNPJ, e-mail and phone, with names as an option. **Choose it** if you only want to protect what Claude Code reads.
- [llm-dlp](https://github.com/yurivenancio30/llm-dlp) (Linux): a proxy made for Claude Code that also covers passwords, server names, images and PDF. **Choose it** if a code agent sees your company's internal data. Its license, PolyForm Shield, restricts competing uses.

## Made for several countries

- [maskwire](https://github.com/Guilherme-Ciano/maskwire) (Go): a proxy with streaming, separate keys per client and an audit log. Covers alphanumeric CNPJ. Names are a preview, and it does not detect addresses. **Choose it** to serve several teams or handle documents from many countries.
- [alcatraz](https://github.com/hoophq/alcatraz) (Go): more Brazilian documents, such as RENAVAM and CNS, and names with an extra module that uses a model. The CNPJ recognizer only accepts digits, and its replacement guide does not describe restoring. **Choose it** to find or mask data without needing it back.
- [wuming](https://github.com/taoq-ai/wuming) (Go): covers several countries and can number markers. The CNPJ detector only accepts digits. **Choose it** to remove data from many countries in a Go program.

## Larger tools and services

- [Presidio](https://github.com/data-privacy-stack/presidio) (Python): extensible, and also handles images. Its [list of kinds](https://github.com/data-privacy-stack/presidio/blob/main/docs/supported_entities.md) has none for Brazil; CPF and CNPJ are in an [open contribution](https://github.com/data-privacy-stack/presidio/pull/2281). **Choose it** if you want to combine models and rules of your own.
- [LiteLLM](https://docs.litellm.ai/docs/proxy/guardrails/pii_masking_v2): a gateway for many AI services. It has [patterns](https://github.com/BerriAI/litellm/blob/main/litellm/proxy/guardrails/guardrail_hooks/litellm_content_filter/patterns.json) for CPF, numeric CNPJ, RG, CEP and phone, and can restore data masked with Presidio. **Choose it** if you already use it and these kinds are enough.
- [Azure Language](https://learn.microsoft.com/en-us/azure/ai-services/language-service/personally-identifiable-information/concepts/entity-categories-list): a paid service with a free allowance. Detects names, addresses, CPF, CNPJ and RG, and [supports Brazilian Portuguese](https://learn.microsoft.com/en-us/azure/ai-services/language-service/personally-identifiable-information/language-support). **Choose it** if you want a vendor behind it and may send the text to it, or run its [container](https://azure.microsoft.com/en-us/pricing/details/language/).
