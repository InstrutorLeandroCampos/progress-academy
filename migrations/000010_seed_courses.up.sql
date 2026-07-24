-- Conteúdo inicial (placeholder) dos 5 cursos descritos em
-- specs/project-spec.md. Preço, descrição e diferenciais por curso devem
-- ser revisados pelo time antes de ir para produção.
INSERT INTO courses
    (slug, title, description, price, track, has_career_mentoring, has_english, duration_access_days)
VALUES
    ('fullstack-developer', 'Fullstack developer',
     'Formação completa em desenvolvimento web: frontend, backend e banco de dados, com aulas síncronas para tirar dúvidas e material assíncrono para estudar no seu ritmo.',
     2997.00, 'fullstack', TRUE, TRUE, 365),

    ('backend-developer', 'Backend developer',
     'APIs, banco de dados e arquitetura de sistemas. Do fundamento de servidor até deploy em produção.',
     1997.00, 'backend', TRUE, FALSE, 365),

    ('frontend-developer', 'Frontend developer',
     'Interfaces modernas, do HTML/CSS a frameworks JavaScript, com foco em performance e acessibilidade.',
     1997.00, 'frontend', TRUE, FALSE, 365),

    ('excel', 'Excel',
     'Excel na prática para análise de dados e produtividade no dia a dia de trabalho.',
     497.00, 'excel', FALSE, FALSE, 365),

    ('ciencia-de-dados', 'Ciência de dados',
     'Estatística, Python e machine learning aplicados a problemas reais de negócio.',
     2497.00, 'data', TRUE, TRUE, 365);
