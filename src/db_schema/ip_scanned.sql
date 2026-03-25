-- tables
-- Table: ip_scanned
CREATE TABLE ip_scanned (
id 		        SERIAL NOT NULL PRIMARY KEY,
ip              VARCHAR(15) NOT NULL, 
port            TEXT NOT NULL,	
protocol	    TEXT NOT NULL,
errors          BOOLEAN NOT NULL,
payload         BYTEA,
scanned_at      TIMESTAMP(0) NOT NULL
);
