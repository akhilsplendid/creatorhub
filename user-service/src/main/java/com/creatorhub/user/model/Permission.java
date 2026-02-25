package com.creatorhub.user.model;

import jakarta.persistence.*;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

/**
 * Permission entity for fine-grained access control
 */
@Entity
@Table(name = "permissions")
@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class Permission {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(nullable = false, unique = true, length = 100)
    private String name;  // content:create, content:edit, analytics:view, etc.

    @Column(length = 200)
    private String description;

    @Column(length = 50)
    private String resource;  // content, analytics, user, etc.

    @Column(length = 20)
    private String action;  // create, read, update, delete, view, etc.
}
