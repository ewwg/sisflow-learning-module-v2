# AI role model routing v1

SisFlow keeps one provider connection (provider, endpoint, API key, timeout and proxy) and allows model lists to be overridden per role.

Example `config.json` fragment:

```json
{
  "ai": { "enabled": true },
  "llm": {
    "provider": "openrouter",
    "base_url": "https://openrouter.ai/api/v1",
    "models": ["provider/shared-fallback"],
    "role_models": {
      "curator": ["provider/curator-model", "provider/shared-fallback"],
      "trainer": ["provider/trainer-model", "provider/shared-fallback"],
      "psychologist": ["provider/psychologist-model", "provider/shared-fallback"],
      "owner": ["provider/owner-model", "provider/shared-fallback"]
    }
  }
}
```

The first available model in a role's list is attempted first. Remaining entries are fallbacks. If a role has no override, the shared `models` list is used. Credentials and provider configuration remain shared; role prompts and permissions remain independent of model selection.

Direct user-selected conversations already persist `active_role`; chat execution now routes every planner and response call through that role's model list.

Autonomous role initiation is exposed through `OwnerInitiationWorker.RunRoleOnce(ctx, role)`. Despite the historical type name, it can initiate any of the four roles. It must be called by a significant event/rule handler. Its `Run` method is intentionally inert; server startup and elapsed time do not trigger LLM calls.
