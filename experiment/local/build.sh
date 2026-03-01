source_path="../../program/"
target_path="./"

echo "build server source code..."
go build -o $target_path ${source_path}server/
echo "done"

echo "build client source code..."
go build -o $target_path ${source_path}client/
echo "done"

echo "build heartbeat source code..."
go build -o $target_path ${source_path}heartbeat/
echo "done"
