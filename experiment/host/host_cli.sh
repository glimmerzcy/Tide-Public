user_name="root"
ssh_port=22222
root_path="~/Tide/experiment/bin"
ips_path="../bin/ips.txt"
config_path="../bin/config.json"
data_path="../data"

# set proxy ip here
proxy_ip="121.37.110.210"

rebuild() {
  source_path="../../program/"
  target_path="../bin"

  # build to linux
  export GOOS=linux
  export GOARCH=amd64
  export CGO_ENABLED=0

  echo "build server source code..."
  go build -o $target_path ${source_path}server/
  echo "done"

  echo "build client source code..."
  go build -o $target_path ${source_path}client/
  echo "done"

  echo "build heartbeat source code..."
  go build -o $target_path ${source_path}heartbeat/
  echo "done"

  distribute_all
}

distribute() {
  file=$1
  ip=$proxy_ip
  scp -r -P $ssh_port $file $user_name@$ip:$root_path
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; distribute_all"
}

distribute_ips() {
  distribute $ips_path
}

distribute_config() {
  distribute $config_path
}


distribute_all() {
  distribute "../bin/*"
}

# 向proxy发消息，运行一次实验
run_proxy() {
  algorithm=$1
  n=$2
  x=$3
  bsize=$4
  payload=$5
  byz=$6
  throttle=$7
  duration=$8

  echo "run proxy:" $algorithm $n $x $bsize $payload $byz $throttle $duration

  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; run_remote $algorithm $n $x $bsize $payload $byz $throttle $duration"

  ip=$proxy_ip
  data_file="$algorithm\_$n\_$x\_$bsize\_$payload\_$byz\_$throttle\_$duration.csv"
  scp -r -P $ssh_port $user_name@$ip:$root_path/$data_path/$data_file $data_path
  echo "fetch data from proxy" $data_file
}
#run_proxy crackle 16 4 400 128 0 200000 120

shut_down() {
  echo "shut down all"
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; shut_down"
}


# 使用netem设置延迟和带宽
# netem_set 100ms 1000000mbit
netem_set() {
#  100ms  1mbit
  delay=$1
  bandwidth=$2
  echo "netem set" $delay $bandwidth
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; netem_set $delay $bandwidth"
}

netem_change() {
  delay=$1
  bandwidth=$2
  echo "netem change" $delay $bandwidth
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; netem_change $delay $bandwidth"
}

# 获取netem的当前配置
netem_get() {
  echo "netem get"
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; netem_get"
}

# 删除所有netem配置
netem_clear() {
  echo "netem clear"
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; netem_clear"
}

clear_remote_log() {
  echo "clear_remote_log"
  ip=$proxy_ip
  ssh -p $ssh_port $user_name@$ip "cd $root_path; . remote_cli.sh; clear_remote_log"
}
