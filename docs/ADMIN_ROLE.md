# Admin roles

Every account has a `role`: `user` or `admin`. New registrations always receive `user`; the request body cannot assign a role. Admin middleware reads the current role from PostgreSQL, so changing a role takes effect on the next admin request without waiting for a new JWT.

## Promote a test account

1. Register the account normally, then apply pending migrations from the project root:

   ```text
   task migrate:up
   ```

2. In GoLand, connect to the same PostgreSQL database used by the API and open a query console.
3. Replace the example email with the account you registered, then run:

   ```sql
   UPDATE users
   SET role = 'admin', updated_at = NOW()
   WHERE LOWER(email) = LOWER('you@example.com')
   RETURNING id, email, role;
   ```

   Confirm that exactly one row is returned with `role = admin`. If no row is returned, check that the account exists in this database and that the email is correct.

4. Log in again, then call `GET {{baseUrl}}/auth/me` with `Authorization: Bearer {{token}}`. The response should include `"role": "admin"`.
5. Test the admin-only route with `GET {{baseUrl}}/admin/me` and the same bearer token. An admin receives their user response; a regular user receives `403 Forbidden`.

To remove admin access, run the same update with `role = 'user'`; the next request to `/admin/me` will be denied. Catalog authoring routes will use the same middleware when that feature is added.

Do not expose role selection through registration or a user-edit endpoint. In production, restrict database access and use a controlled operational process for granting admin privileges.