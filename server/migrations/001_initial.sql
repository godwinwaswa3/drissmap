CREATE DATABASE IF NOT EXISTS drissmap_housing
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

USE drissmap_housing;

-- USER ACCOUNTS
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(190) NOT NULL UNIQUE,
    phone VARCHAR(30) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('tenant','landlord','agent','admin')
        NOT NULL DEFAULT 'tenant',
    status ENUM('active','suspended','pending')
        NOT NULL DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- PROPERTY LISTINGS
CREATE TABLE properties (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    owner_id BIGINT UNSIGNED NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    property_type VARCHAR(60) NOT NULL,
    listing_type ENUM('rent','sale') NOT NULL,
    price DECIMAL(15,2) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'KES',
    bedrooms SMALLINT UNSIGNED DEFAULT 0,
    bathrooms SMALLINT UNSIGNED DEFAULT 0,
    area_sqm DECIMAL(10,2),
    county VARCHAR(100) NOT NULL,
    town VARCHAR(100) NOT NULL,
    neighborhood VARCHAR(120),
    address VARCHAR(255),
    latitude DECIMAL(10,7),
    longitude DECIMAL(10,7),
    furnished BOOLEAN DEFAULT FALSE,
    parking_spaces SMALLINT UNSIGNED DEFAULT 0,
    status ENUM(
        'draft','pending','active','rejected',
        'let','sold','archived'
    ) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_properties_owner
        FOREIGN KEY (owner_id) REFERENCES users(id),

    INDEX idx_property_search (
        listing_type, status, county, town, price
    ),
    INDEX idx_property_owner (owner_id),
    INDEX idx_property_location (latitude, longitude),
    INDEX idx_property_type (property_type)
) ENGINE=InnoDB;

-- PROPERTY PHOTOGRAPHS
CREATE TABLE property_images (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    property_id BIGINT UNSIGNED NOT NULL,
    image_url VARCHAR(500) NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE,
    sort_order INT UNSIGNED DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_images_property
        FOREIGN KEY (property_id)
        REFERENCES properties(id)
        ON DELETE CASCADE,

    INDEX idx_images_property (property_id)
) ENGINE=InnoDB;

-- AMENITY CATALOGUE
CREATE TABLE amenities (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(120) NOT NULL UNIQUE
) ENGINE=InnoDB;

-- PROPERTY AMENITIES
CREATE TABLE property_amenities (
    property_id BIGINT UNSIGNED NOT NULL,
    amenity_id BIGINT UNSIGNED NOT NULL,

    PRIMARY KEY (property_id, amenity_id),

    FOREIGN KEY (property_id)
        REFERENCES properties(id) ON DELETE CASCADE,

    FOREIGN KEY (amenity_id)
        REFERENCES amenities(id) ON DELETE CASCADE
) ENGINE=InnoDB;

-- SAVED PROPERTIES
CREATE TABLE favorites (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    property_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    UNIQUE KEY unique_favorite (user_id, property_id),

    FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE,

    FOREIGN KEY (property_id)
        REFERENCES properties(id) ON DELETE CASCADE
) ENGINE=InnoDB;

-- PROPERTY ENQUIRIES
CREATE TABLE enquiries (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    property_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NULL,
    contact_name VARCHAR(150) NOT NULL,
    contact_email VARCHAR(190) NOT NULL,
    contact_phone VARCHAR(30),
    message TEXT NOT NULL,
    status ENUM('new','read','replied','closed')
        DEFAULT 'new',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (property_id)
        REFERENCES properties(id) ON DELETE CASCADE,

    FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE SET NULL,

    INDEX idx_enquiries_property (property_id, created_at)
) ENGINE=InnoDB;

-- PROPERTY VIEWING REQUESTS
CREATE TABLE viewing_requests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    property_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    scheduled_at DATETIME NOT NULL,
    message TEXT,
    status ENUM(
        'pending','confirmed','completed',
        'cancelled','rejected'
    ) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (property_id)
        REFERENCES properties(id) ON DELETE CASCADE,

    FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE,

    INDEX idx_viewings_owner_request (
        property_id, scheduled_at, status
    )
) ENGINE=InnoDB;

-- INITIAL AMENITIES
INSERT IGNORE INTO amenities (name, slug) VALUES
('Water Supply', 'water-supply'),
('Electricity', 'electricity'),
('Parking', 'parking'),
('Security', 'security'),
('WiFi', 'wifi'),
('Swimming Pool', 'swimming-pool'),
('Gym', 'gym'),
('Balcony', 'balcony'),
('Garden', 'garden'),
('Borehole', 'borehole'),
('Hot Shower', 'hot-shower'),
('CCTV', 'cctv'),
('Backup Generator', 'backup-generator'),
('Furnished', 'furnished');

