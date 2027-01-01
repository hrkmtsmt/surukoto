CREATE TABLE `backlog` (`id` text,`title` text NOT NULL,`created_at` datetime NOT NULL,PRIMARY KEY (`id`));
CREATE TABLE `focus` (`id` text,`title` text NOT NULL,`created_at` datetime NOT NULL,`promoted_at` datetime NOT NULL,`position` integer NOT NULL DEFAULT 0,PRIMARY KEY (`id`));
CREATE TABLE `done` (`id` text,`title` text NOT NULL,`created_at` datetime NOT NULL,`completed_at` datetime NOT NULL,PRIMARY KEY (`id`));
CREATE TABLE `config` (`key` text,`value` text NOT NULL,PRIMARY KEY (`key`));

INSERT INTO backlog VALUES('01MB147K0EQF7F0B5V9FB2XS01','Backlog second','2026-12-03 09:00:00.782265+00:00');
INSERT INTO backlog VALUES('01MB147K0EQF7F0B5V9FB2XS02','Backlog first','2026-12-01 09:00:00+00:00');
INSERT INTO focus VALUES('01MB147K0EQF7F0B5V9FB2XS03','Focus second','2026-12-02 09:00:00+00:00','2026-12-06 09:00:00.787608+00:00',0);
INSERT INTO focus VALUES('01MB147K0EQF7F0B5V9FB2XS04','Focus first','2026-12-04 09:00:00+00:00','2026-12-05 09:00:00+00:00',-1);
INSERT INTO done VALUES('01MB147K0EQF7F0B5V9FB2XS05','Done newer','2026-11-01 09:00:00+00:00','2026-12-08 09:00:00.77675+00:00');
INSERT INTO done VALUES('01MB147K0EQF7F0B5V9FB2XS06','Done older','2026-11-02 09:00:00+00:00','2026-12-07 09:00:00+00:00');
INSERT INTO config VALUES('focus.limit','3');
