. ./setup.sh

# 根据传入参数修改配置文件
sed_config() {
  n=$1
  x=$2
  bsize=$3
  payload=$4
  byz=$5
  throttle=$6
  duration=$7

  sed -i 's/"total":.*$/"total": '"$n"',/' $config_path
  sed -i 's/"x":.*$/"x": '"$x"',/' $config_path
  sed -i 's/"bsize":.*$/"bsize": '"$bsize"',/' $config_path

  sed -i 's/"payload_size":.*$/"payload_size": '"$payload"',/' $config_path
  sed -i 's/"byz":.*$/"byz": '"$byz"',/' $config_path

  sed -i 's/"Throttle":.*$/"Throttle": '"$throttle"',/' $config_path
  sed -i 's/"duration":.*$/"duration": '"$duration"',/' $config_path
}

run_single_client() {
  nodeId=$1
  echo "run client:" $nodeId
  ./client -sim=$sim -log_dir=$log_path/client -log_level=$log_level -nodeId=$nodeId
}

run_single_server() {
  algorithm=$1 nodeId=$2
  echo "run server:" $algorithm $nodeId
  ./server -sim=$sim -log_dir=$log_path/server -log_level=$log_level -algorithm=$algorithm -data_dir=$data_path -nodeId=$nodeId
}

run_heartbeat() {
  mode=$1
  echo "run heartbeat, mode:" $mode
  ./heartbeat -log_dir=$log_path/heartbeat -log_level=$log_level -mode=$mode
}
