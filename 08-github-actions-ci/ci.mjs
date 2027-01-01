console.log("ci-ok:", process.version);
if (!process.version.startsWith("v20.11.0")) process.exit(1);
