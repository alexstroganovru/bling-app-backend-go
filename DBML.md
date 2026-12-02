# DBML - Database Markup Language

```dbml
// Use DBML to define your database structure
// Docs: https://dbml.dbdiagram.io/docs

TablePartial primaryKey [headerColor: #000] { uuid uuid [pk, not null] }

TablePartial createAt   { created_at timestamp [default: `NOW()`] }
TablePartial updateAt   { updated_at timestamp [default: `NOW()`] }
TablePartial softDelete { deleted_at timestamp [default: null] }

TablePartial order { sort_order int [default: 1] }

Enum language { 
  RU
  EN
}

Enum socialNetwork {
  TELEGRAM
  INSTAGRAM
  YOUTUBE
  TIKTOK
  X
  VK
}


// --- USER ---

tablegroup user_group {
  users
}

TablePartial editorOneToMany { editor_id uuid [ref: > users.uuid, default: null] }

Enum userStatus {
  ACTIVE
  LOCKED
  DISABLED
}

Table users {
  ~primaryKey

  username varchar [default: null]
  password varchar [default: null]
  status userStatus [default: 'ACTIVE']

  token_version int [default: 0]
  failed_login_attempts int [default: 0]

  locked_until timestamp [default: null]
  last_login_at timestamp [default: null]

  ~createAt
  ~updateAt
  ~softDelete
}


// --- WORKSPACE ---

tablegroup workspace_group {
  workspaces
  workspace_logs

  workspace_memberships
}


Enum workspaceStatus {
  ACTIVE
  PAUSE
  STOP
  BAN
}
Enum workspaceLogType {
  ADD
  UPDATE
  CHANGE_STATUS

  ADD_MEMBER
  UPDATE_MEMBER
  CHANGE_STATUS_MEMBER

  ADD_ACCOUNT

  ADD_ACCOUNT_GROUP
  UPDATE_ACCOUNT_GROUP
}

Enum workspaceRole {
  OWNER
  MANAGER
  ANALYST
  
  VIDEO_EDITOR
  PHOTO_EDITOR
  COPYWRITER
  
  CLIENT

  GUEST
}

Enum workspaceRoleStatus {
  ACTIVE
  PAUSE
  STOP
}


Table workspaces {
  ~primaryKey

  name varchar [default: null]
  slug varchar [default: null]
  status workspaceStatus [default: "ACTIVE"]

  ~createAt
  ~updateAt
  ~softDelete
}

Table workspace_logs {
  ~primaryKey
  
  ~editorOneToMany
  model_id uuid [ref: > workspaces.uuid, not null]

  type workspaceLogType [not null]
  data jsonb [default: null]

  ~createAt
}

Table workspace_memberships {
  ~primaryKey
  
  workspace_id uuid [ref: > workspaces.uuid, not null]
  user_id uuid [ref: > users.uuid, not null]

  role workspaceRole [default: "GUEST"]
  status workspaceRoleStatus [default: "ACTIVE"]

  ~createAt
  ~updateAt
  ~softDelete
}


// --- PROJECT ---

tablegroup project_group {
  projects
  project_logs

  project_accounts
  project_account_groups
}


Enum projectStatus {
  ACTIVE
  PAUSE
  STOP
  BAN
}
Enum projectLogType { ADD }


Table projects {
  ~primaryKey

  workspace_id uuid [ref: > workspaces.uuid, default: null]
  
  name varchar [default: null]
  slug varchar [default: null]
  status projectStatus [default: "ACTIVE"]

  ~createAt
  ~updateAt
  ~softDelete
}

Table project_logs {
  ~primaryKey
  ~editorOneToMany

  model_id uuid [ref: > projects.uuid, not null]

  type projectLogType [not null]
  data jsonb [default: null]

  ~createAt
}

Table project_account_groups {
  ~primaryKey
  ~order
  
  project_id uuid [ref: > projects.uuid, not null]

  title varchar [default: null]

  ~createAt
  ~updateAt
}

Table project_accounts {
  ~primaryKey
  ~order

  project_id uuid [ref: > projects.uuid, not null]
  project_group_id uuid [ref: > project_account_groups.uuid, default: null]

  account_id uuid [ref: > accounts.uuid, not null]

  ~createAt
  ~updateAt
  ~softDelete
}


// --- ACCOUNT ---

tablegroup account_group {
  accounts
  account_logs

  account_contents
}


Enum accountStatus { NEW }
Enum accountLogType { ADD }


Table accounts {
  ~primaryKey

  type socialNetwork
  status accountStatus [default: "NEW"]

  credentials jsonb [default: null]

  ~createAt
  ~updateAt
  ~softDelete
}

Table account_logs {
  ~primaryKey
  ~editorOneToMany

  model_id uuid [ref: > accounts.uuid, not null]

  type accountLogType [not null]
  data jsonb [default: null]

  ~createAt
}

Table account_contents {
  account_id uuid [ref: - accounts.uuid, not null]
  content_id uuid [ref: - contents.uuid, not null]
}


// --- CONTENT ---

tablegroup content_group {
  contents
  content_logs

  content_setting_templates
}


Enum contentStatus { NEW }
Enum contentLogType {
  ADD
  UPDATE
  CHANGE_STATUS
}


Table contents {
  ~primaryKey

  template_id uuid [ref: > content_setting_templates.uuid, default: null]

  title varchar [default: null]
  text text [default: null]

  status contentStatus [default: "NEW"]
  
  ~createAt
  ~updateAt
  ~softDelete
}

Table content_logs {
  ~primaryKey
  ~editorOneToMany

  model_id uuid [ref: > contents.uuid, not null]

  type contentLogType [not null]
  data jsonb [default: null]

  ~createAt
}

Table content_setting_templates {
  ~primaryKey

  type socialNetwork [default: null]

  media jsonb [default: null]
  text jsonb [default: null]

  ~createAt
  ~updateAt
  ~softDelete
}
```