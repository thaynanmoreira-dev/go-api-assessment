CREATE TABLE clients (
    id               BIGSERIAL PRIMARY KEY,
    nome             VARCHAR(255)   NOT NULL,
    email            VARCHAR(255)   NOT NULL UNIQUE,
    tipo_solicitacao VARCHAR(255)   NOT NULL,
    valor_patrimonio NUMERIC(15, 2) NOT NULL,
    status           VARCHAR(50)    NOT NULL DEFAULT 'Aguardando Análise',
    prioridade       VARCHAR(50),
    pipefy_card_id   VARCHAR(100),
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE webhook_events (
    id           BIGSERIAL PRIMARY KEY,
    event_id     VARCHAR(100) NOT NULL UNIQUE,  -- idempotency key
    card_id      VARCHAR(100) NOT NULL,
    client_email VARCHAR(255) NOT NULL,
    timestamp    TIMESTAMPTZ  NOT NULL,
    processed_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_clients_email ON clients(email);
CREATE INDEX idx_webhook_events_event_id ON webhook_events(event_id);
