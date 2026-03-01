. ./setup.sh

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

run_sim_test() {
    algorithm=$1
    n=$2
    x=$3
    bsize=$4
    payload=$5
    byz=$6
    throttle=$7
    duration=$8

    echo "run simulation test:" $algorithm $n $x $bsize $payload $byz $throttle $duration
    sed_config $n $x $bsize $payload $byz $throttle $duration
    run_single_server $algorithm &
    run_heartbeat "start"
    run_single_client &
    run_heartbeat "stop"

    echo "test finished."
    echo ""
}

run_multi_process_test() {
  sim=false

    algorithm=$1
    n=$2
    x=$3
    bsize=$4
    payload=$5
    byz=$6
    throttle=$7
    duration=$8

    echo "run multi-process test:" $algorithm $n $x $bsize $payload $byz $throttle $duration

    sed_config $n $x $bsize $payload $byz $throttle $duration

    for NodeID in $(seq 1 1 $n); do
      run_single_server $algorithm $NodeID &
    done

    run_heartbeat "start"

    for NodeID in $(seq 1 1 $n); do
      run_single_client $NodeID &
    done

    run_heartbeat "stop"

    echo "test finished."
    echo ""
}
