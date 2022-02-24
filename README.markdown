#GL Charge
Create a backend that will allow users to reserve connectors on charge points. The API should perform basic CRUD operations for creating users, charge points and connectors.



Entities and relations: A user should have an ID and a name. A charge point must have an unique ID (with max 20 characters!) and a list of connectors. A connector must have an ID (starts with 1!) and can be in two states: Available and Reserved. If a connector is available, it can be reserved. If it is already reserved, respond accordingly.

You must:

Create a REST API in Go (framework does not matter)
Use database of your choice
Create an OpenAPI (Swagger) specification to describe the API
Include documentation to run the application
Include unit tests
Bonus points for:

Using best practices
Using Docker
Including integration tests
Using design patterns
Any other additions that improves the workflow of the application