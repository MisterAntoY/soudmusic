# Sound Music — Acta de Reunião & Arquitetura V1 (Resumo Executivo)

## 1. Contexto e Identificação
- **Data:** 14 de Novembro de 2026
- **Local:** Escritório da JPNovobrilho, Zango 2, Luanda
- **Participantes:** Vanilson Ribeiro, António Mendes, Eng.º Justo Pina, Eng.º João Vemba, Eng.º Fernando Lucamba, Eng.º António Soma (Sommar).
- **Entidade Operadora:** JPNovobrilho

## 2. Os Três Pilares de Negócio
1. **Distribuição:** Divulgação de produções musicais e descoberta.
2. **Registo e Tratamento Legal:** Apoio à titularidade e direitos de autor (ex: parcerias com Ministério da Cultura).
3. **Agência e Produção:** Intermediação entre artistas, estúdios e produtoras.

## 3. Deliberações do MVP (3 Meses)
- **Autenticação Obrigatória:** Rastreabilidade e segurança contra uso indevido de beats.
- **Formatos Suportados:** MP3, WAV, M4A (Áudio) e MP4 (Vídeo opcional).
- **Funcionalidades Chave:** 
  - Perfis artísticos & Artist Studio.
  - Catálogo musical & publicação de prévias.
  - Feed paginado por cursor.
  - Player de áudio (meta p95 < 3s).
  - Interações sociais (gostos, comentários, seguidores).
  - Botão «Quero o lançamento» (validação de interesse comercial).
- **Arquitetura Tecnológica:** Monólito modular estruturado por domínios (Go/NestJS, PostgreSQL, Prisma, Supabase Auth, Cloudflare R2). API `/api/v1`.
