var secondHighest = function(s) {

    let fst = -1;
    let snd = -1;

    for (let i = 0; i < s.length; i++) {

        let c = s[i];

        if (c >= '0' && c <= '9') {

            let dig = Number(c);

            if (dig > fst) {

                snd = fst;
                fst = dig;
            }
            else if (dig < fst && dig > snd) {

                snd = dig;
            }
        }
    }

    return snd;
};
