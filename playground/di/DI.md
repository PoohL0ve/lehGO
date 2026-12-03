# Dependecy Injection
DI enhaces writing tests and general functions. It is a **design pattern** where a struct or function receives the tools (dependencies) it needs from the outside, rather than creating or hardcoding them inside itself. However, DI do not always require third party frameworks. Inject simply means to pass in. DI allows us to use interfaces which makes testing easier especially for functions that only display output in the console or do not return anything. It allows us to make simple *mocks* to test a function.

## Mocking
Dependency Injection makes **mocking** possible, as mocking is the process of creating fake objects that can be *injected* into a mechanism for testing. This allows developers to easily take note of different dependencies without the need to interfere with the code logic. By using DI and mocks together, they offer important benefits:
- **Isolation**: Mocks ensure that the tests only verify the logic of the unit being tested, away from external systems like DBs, filesystems, and network services.
- **Control**: Developers have total control with mocks as they can create them to return both errors and what they want without touching the actual code of the system.
- **Verification**: Mocks can track interactions, verifying that the code under test called specific methods with the correct arguments.

A mock is a **test double** that has:
- **Stub/Fake**: lightweight replacement that returns hardcoded data or errors.
- **Spy**: Replacement that records what occured, like the number of times a function was called and the type of arguments it used. This is useful information for logging that can be used to see how the test performed.
- **Mock**: spy with built-in expectations that automatically fails the test if it isn't called the exact way you specified.