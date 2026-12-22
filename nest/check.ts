import "reflect-metadata";
import { Body, type CanActivate, Controller, type ExecutionContext, Get, Inject, Injectable, Module, NotFoundException, type OnApplicationShutdown, Param, ParseIntPipe, Post, SetMetadata, StandardSchemaValidationPipe, UsePipes, ValidationPipe } from "@nestjs/common";
import { APP_GUARD, NestFactory, Reflector } from "@nestjs/core";
import { Test } from "@nestjs/testing";
import { IsInt, IsString, Min } from "class-validator";
import { z } from "zod";

const PUBLIC = "public"; const Public = () => SetMetadata(PUBLIC, true); const STORE = Symbol("STORE");
interface Store { find(id: number): string | undefined }
class NewOrder { @IsString() name: string; @IsInt() @Min(1) amount: number }
interface Loose { amount: number }
const schema = z.object({ amount: z.number().int().positive() });
let bodySeenByGuard: unknown; let closed = false;

@Injectable()
class AuthGuard implements CanActivate {
  constructor(private readonly reflector: Reflector) {}
  canActivate(context: ExecutionContext) { bodySeenByGuard = context.switchToHttp().getRequest().body; return this.reflector.getAllAndOverride<boolean>(PUBLIC, [context.getHandler(), context.getClass()]) ?? false; }
}
@Injectable()
class Service implements OnApplicationShutdown { constructor(@Inject(STORE) private readonly store: Store) {} name(id: number) { const name = this.store.find(id); if (!name) throw new NotFoundException(); return { name }; } onApplicationShutdown() { closed = true; } }
@Controller("orders")
class Orders {
  constructor(private readonly service: Service) {}
  @Public() @Get("me") me() { return "me"; }
  @Public() @Get(":id") one(@Param("id", ParseIntPipe) id: number) { return this.service.name(id); }
  @Get() all() { return []; }
  @Public() @Post("class") byClass(@Body() body: NewOrder) { return body; }
  @Public() @Post("loose") loose(@Body() body: Loose) { return body; }
  @Public() @Post("fail") fail() { throw new Error("secret text"); }
}
@Controller("schemas")
class Schemas {
  @Public() @UsePipes(new StandardSchemaValidationPipe()) @Post("checked") checked(@Body({ schema }) body: z.infer<typeof schema>) { return body; }
  @Public() @Post("unchecked") unchecked(@Body({ schema }) body: Loose) { return body; }
}
@Module({ controllers: [Orders, Schemas], providers: [Service, { provide: STORE, useFactory: async () => ({ find: (id: number) => (id === 1 ? "one" : undefined) }) }, { provide: APP_GUARD, useClass: AuthGuard }] })
class App {}

const app = await NestFactory.create(App, { logger: false, routeConflictPolicy: { duplicate: "error", shadow: "warn" } });
app.useGlobalPipes(new ValidationPipe({ whitelist: true, forbidNonWhitelisted: true, transform: true })); app.enableShutdownHooks(); await app.listen(0); const url = await app.getUrl();
const post = async (path: string, body: unknown) => { const r = await fetch(url + path, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(body) }); return `${r.status} ${await r.text()}`; };
const get = async (path: string) => { const r = await fetch(url + path); return `${r.status} ${await r.text()}`; };
console.log("closed by default:", await get("/orders")); console.log("first match:", await get("/orders/me"), "|", await get("/orders/1"), "|", await get("/orders/9"), "|", await get("/orders/x"));
console.log("class, wrong:", await post("/orders/class", { name: "a", amount: 0, extra: 1 })); console.log("guard saw it before the pipe:", JSON.stringify(bodySeenByGuard)); console.log("class, right:", await post("/orders/class", { name: "a", amount: 2 }));
console.log("interface, wrong:", await post("/orders/loose", { amount: "x", extra: 1 })); console.log("schema, wrong:", await post("/schemas/checked", { amount: -1 })); console.log("schema without the pipe:", await post("/schemas/unchecked", { amount: -1 })); console.log("error:", await post("/orders/fail", {}));
await app.close(); console.log("closed:", closed);
const test = await Test.createTestingModule({ imports: [App] }).overrideProvider(STORE).useValue({ find: () => "fake" }).compile(); console.log("fake:", JSON.stringify(test.get(Service).name(5))); await test.close();
