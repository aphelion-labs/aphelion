# Changelog

## 1.0.0 (2026-12-29)


### Features

* **daemon:** discover sessions and emit the agent-neutral session feed ([#1](https://github.com/aphelion-labs/aphelion/issues/1)) ([#27](https://github.com/aphelion-labs/aphelion/issues/27)) ([66ff3ec](https://github.com/aphelion-labs/aphelion/commit/66ff3eca7b1ae1cfb3cdd9a5572c500e98ca668d))
* **hub:** a database and projects of several repositories ([#98](https://github.com/aphelion-labs/aphelion/issues/98)) ([#99](https://github.com/aphelion-labs/aphelion/issues/99)) ([3d4795b](https://github.com/aphelion-labs/aphelion/commit/3d4795bcc6c397eeb3a511029f1bdb0b74e319e7))
* **hub:** serve live session state to local clients ([#2](https://github.com/aphelion-labs/aphelion/issues/2)) ([#53](https://github.com/aphelion-labs/aphelion/issues/53)) ([996a585](https://github.com/aphelion-labs/aphelion/commit/996a585a8f14eb765209fa9e4ddc1de3dd6ac5d4))
* **knowledge:** fill a search answer up to ten notes ([#4](https://github.com/aphelion-labs/aphelion/issues/4)) ([#129](https://github.com/aphelion-labs/aphelion/issues/129)) ([231a963](https://github.com/aphelion-labs/aphelion/commit/231a963e6b1575b43c5eb4f458cdbac38569b7c7))
* **knowledge:** graph schema, write, link, supersede, retract and keyword search ([#3](https://github.com/aphelion-labs/aphelion/issues/3)) ([#87](https://github.com/aphelion-labs/aphelion/issues/87)) ([d0d5962](https://github.com/aphelion-labs/aphelion/commit/d0d596299997e3b4fdbf278801fa9739ac5121c0))
* **mcp:** tools for agents to see sessions and use the knowledge base ([#7](https://github.com/aphelion-labs/aphelion/issues/7)) ([#121](https://github.com/aphelion-labs/aphelion/issues/121)) ([0c9ee52](https://github.com/aphelion-labs/aphelion/commit/0c9ee523c2c2a131c750a866af0edaf822d22c1d))
* **tickets:** github issues and pull requests in the hub, with the agent working each ([#8](https://github.com/aphelion-labs/aphelion/issues/8)) ([#85](https://github.com/aphelion-labs/aphelion/issues/85)) ([737606d](https://github.com/aphelion-labs/aphelion/commit/737606d0770512995ab1a7b8a0fdeccda8c94f61))
* **tui:** a colourful look that separates the parts of the window ([#125](https://github.com/aphelion-labs/aphelion/issues/125)) ([#126](https://github.com/aphelion-labs/aphelion/issues/126)) ([d8cd8ac](https://github.com/aphelion-labs/aphelion/commit/d8cd8ac8e4b9d7ef7c1fa85e969c65c030c4ab7a))
* **tui:** colours, layout and a style guide ([#72](https://github.com/aphelion-labs/aphelion/issues/72)) ([#73](https://github.com/aphelion-labs/aphelion/issues/73)) ([c04e9e6](https://github.com/aphelion-labs/aphelion/commit/c04e9e61798c8515740f03473a9b729200d02b1d))
* **tui:** key help by place, ctrl-l gives way in neovim, alt-g keeps the full screen ([#138](https://github.com/aphelion-labs/aphelion/issues/138)) ([#140](https://github.com/aphelion-labs/aphelion/issues/140)) ([76df35d](https://github.com/aphelion-labs/aphelion/commit/76df35d9c5a473576002b990f6cccab51b197717))
* **tui:** live list of the sessions on this machine ([#9](https://github.com/aphelion-labs/aphelion/issues/9)) ([#65](https://github.com/aphelion-labs/aphelion/issues/65)) ([9e4a016](https://github.com/aphelion-labs/aphelion/commit/9e4a01641276abcf20158ce8c1b67864a84e56f5))
* **tui:** one window with the sessions and your code in neovim ([#79](https://github.com/aphelion-labs/aphelion/issues/79)) ([#88](https://github.com/aphelion-labs/aphelion/issues/88)) ([9a0d1f0](https://github.com/aphelion-labs/aphelion/commit/9a0d1f083e6ab2eb8a013214abdd2554f11e7871))
* **tui:** see what a session changed ([#80](https://github.com/aphelion-labs/aphelion/issues/80)) ([#141](https://github.com/aphelion-labs/aphelion/issues/141)) ([2c4efce](https://github.com/aphelion-labs/aphelion/commit/2c4efce8fe7cefe2f94d0b62d0c778e96c32cdf7))
* **tui:** several sessions side by side, hide and undo ([#81](https://github.com/aphelion-labs/aphelion/issues/81)) ([#142](https://github.com/aphelion-labs/aphelion/issues/142)) ([845161a](https://github.com/aphelion-labs/aphelion/commit/845161a747e9ee8f3c85ed5a544d18adc2b8768d))
* **tui:** start an agent inside aphelion and answer it there ([#10](https://github.com/aphelion-labs/aphelion/issues/10)) ([#110](https://github.com/aphelion-labs/aphelion/issues/110)) ([ff3cb17](https://github.com/aphelion-labs/aphelion/commit/ff3cb17521167aee1727ae5a29b975be885952b8))


### Bug fixes

* **changes:** one git diff for the page instead of one per file ([#154](https://github.com/aphelion-labs/aphelion/issues/154)) ([a1d61f8](https://github.com/aphelion-labs/aphelion/commit/a1d61f817d53a7206848bc4ae16b024b6546b602))
* **daemon:** check the hook log folder while the daemon runs and end a session once ([#108](https://github.com/aphelion-labs/aphelion/issues/108)) ([abf4dac](https://github.com/aphelion-labs/aphelion/commit/abf4dac842a1c1395299f00d135411b5d43b1653))
* **daemon:** daemon hardening follow-ups from the review of the session feed ([#45](https://github.com/aphelion-labs/aphelion/issues/45)) ([#86](https://github.com/aphelion-labs/aphelion/issues/86)) ([b8d2bdc](https://github.com/aphelion-labs/aphelion/commit/b8d2bdc353e5b37c59567c998062ced3557f3381))
* hide git's variables from tests in the pre-push hook ([#102](https://github.com/aphelion-labs/aphelion/issues/102)) ([93ffc63](https://github.com/aphelion-labs/aphelion/commit/93ffc632d9e5f59f3c999aadbce8360c1507eb42))
* **knowledge:** a decision can disappear when it is replaced the wrong way, and smaller gaps ([#120](https://github.com/aphelion-labs/aphelion/issues/120)) ([7f0963c](https://github.com/aphelion-labs/aphelion/commit/7f0963c351304ce9cebc58c17115deb7e42d4c21))
* **mcp:** fast tests for the agent tools, and only claude code writes as claude code ([#127](https://github.com/aphelion-labs/aphelion/issues/127)) ([#128](https://github.com/aphelion-labs/aphelion/issues/128)) ([e8d90bb](https://github.com/aphelion-labs/aphelion/commit/e8d90bbc7503fe49f4015d7a50e57d33903e27ff))
* **pickup:** let subagents work for more than 10 minutes ([#69](https://github.com/aphelion-labs/aphelion/issues/69)) ([2cc57a8](https://github.com/aphelion-labs/aphelion/commit/2cc57a826b5288877c309ccf7a96f6f67aa87ab4))
* **pickup:** open a pull request for tickets without a spec step ([#71](https://github.com/aphelion-labs/aphelion/issues/71)) ([aa1ae4d](https://github.com/aphelion-labs/aphelion/commit/aa1ae4d099da3fbdc7e8118887337fc9f6469fb2))
* **pickup:** stop a run at a time limit ([#67](https://github.com/aphelion-labs/aphelion/issues/67)) ([d1ddc47](https://github.com/aphelion-labs/aphelion/commit/d1ddc47535039aa7223b5bd6ba7d0964a3ad7fa7))
* record blocked pickup runs as blocked ([#36](https://github.com/aphelion-labs/aphelion/issues/36)) ([3d49654](https://github.com/aphelion-labs/aphelion/commit/3d49654bbfab5b30cd54f2e4142fa19373551cda))
* restart an apply run the owner unblocked ([#40](https://github.com/aphelion-labs/aphelion/issues/40)) ([1b2b7a8](https://github.com/aphelion-labs/aphelion/commit/1b2b7a8a102fb6d1152e6835f3c035df3b663c48))
* **tui:** a hanging neovim keeps you from the list, and quitting loses history ([#113](https://github.com/aphelion-labs/aphelion/issues/113)) ([9c0a58e](https://github.com/aphelion-labs/aphelion/commit/9c0a58ec0bf778aea64da514997f7f1efe464a7d))
* **tui:** a session in two columns comes together in one on enter ([#156](https://github.com/aphelion-labs/aphelion/issues/156)) ([d00317c](https://github.com/aphelion-labs/aphelion/commit/d00317c1879b9da6e7c58b66b57fc16cd9627122))
* **tui:** ctrl-l in the rightmost split hands on neovim 0.13.0's mappings ([#151](https://github.com/aphelion-labs/aphelion/issues/151)) ([872648b](https://github.com/aphelion-labs/aphelion/commit/872648b586e71be18aef3722fac6b8f67f4f3fff))
* **tui:** draw quiet text in a grey of the 256-colour palette, also in the window ([#124](https://github.com/aphelion-labs/aphelion/issues/124)) ([e92336a](https://github.com/aphelion-labs/aphelion/commit/e92336a52f06e1b807d421048bbf2fec6c150fbd))
* **tui:** keep drawing the code while alt-n's message stands ([#135](https://github.com/aphelion-labs/aphelion/issues/135)) ([2d468dd](https://github.com/aphelion-labs/aphelion/commit/2d468dd1d5361bd18c066b74d0bce24b8d1ef2d1))
* **tui:** let a waiting neovim end on quit, and refuse the window inside itself ([#109](https://github.com/aphelion-labs/aphelion/issues/109)) ([7672621](https://github.com/aphelion-labs/aphelion/commit/767262189929420a684983e55cb527cd4e0bcf49))
* **tui:** quiet text is too strong on light themes ([#84](https://github.com/aphelion-labs/aphelion/issues/84)) ([#89](https://github.com/aphelion-labs/aphelion/issues/89)) ([1a3a8a7](https://github.com/aphelion-labs/aphelion/commit/1a3a8a7392d494443df5fd827e632903625da311))
* **tui:** shift-enter in an agent makes a new line instead of sending the message ([#137](https://github.com/aphelion-labs/aphelion/issues/137)) ([#139](https://github.com/aphelion-labs/aphelion/issues/139)) ([4e67cf2](https://github.com/aphelion-labs/aphelion/commit/4e67cf2eca81d4bef4424de04b82b0cfcd93c451))


### Dependencies

* bump github.com/charmbracelet/x/ansi from 0.12.0 to 0.12.2 in the tui group ([#107](https://github.com/aphelion-labs/aphelion/issues/107)) ([150d60e](https://github.com/aphelion-labs/aphelion/commit/150d60e983dfeda33572e0aa3c3aeb3f389ca317))
