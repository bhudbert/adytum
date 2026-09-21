-- Migration 021: Align organization types (Administration, Entreprise, Pôle, Service, Équipe)

UPDATE organizations SET type = 'POLE' WHERE type = 'SUBSIDIARY';
UPDATE organizations SET type = 'SERVICE' WHERE type = 'DEPARTMENT';
