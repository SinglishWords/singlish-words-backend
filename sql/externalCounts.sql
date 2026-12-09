CREATE TABLE IF NOT EXISTS external_response_count (
    cue      VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    response VARCHAR(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    n        INT NOT NULL,
    PRIMARY KEY (cue, response)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS external_cue_total (
    cue         VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    respondents INT NOT NULL,
    PRIMARY KEY (cue)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;